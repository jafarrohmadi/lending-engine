# Requirements: Ledger Integrity and EOD Resilience

## Introduction
Makes the ledger and account state agree, and makes the EOD batch and outbox tolerate failures. Several items are accounting policy decisions and are marked as such. Source plan tasks: 8, 9.

Depends on: `security-fixes` (safety-net tests, tenant scoping). Out of scope: money type (spec `decimal-migration`).

## Requirements

### Requirement 1: Manual transactions
**User Story:** As an operator, I want manual ledger entries not to corrupt balances, so that the ledger and account totals stay consistent.

#### Acceptance Criteria
1. [NEEDS OWNER DECISION] The system SHALL either apply `POST /transactions` through the account aggregate so balances update, or restrict it to non-financial adjustment types.
2. WHEN a manual transaction is created THEN the ledger total and the account totals SHALL still reconcile.
3. WHEN a transaction type is rejected THEN the system SHALL return a validation error and write nothing.

### Requirement 2: Complete journal posting
**User Story:** As an accountant, I want every financial event to post balanced journals, so that the GL is complete.

#### Acceptance Criteria
1. [NEEDS OWNER DECISION] The system SHALL define the posting for penalty accrual and fee accrual, and SHALL post them in EOD.
2. WHEN a payment is reversed THEN the reversal journal SHALL mirror the original lines by component (principal, interest, penalty, fee), not always cash against principal.
3. WHEN a journal entry is saved THEN its debits SHALL equal its credits, enforced in code and by a database check.
4. WHEN `EnableJournalEntries` is false THEN no journal SHALL be written, as today.
5. WHEN a partial payment or an overpayment is reversed THEN balances, schedules and journals SHALL return to the pre-payment state.

### Requirement 3: Reconciliation
**User Story:** As an auditor, I want to prove the ledger matches the accounts, so that drift is detected.

#### Acceptance Criteria
1. The system SHALL provide a reconciliation query that compares journal totals with account paid and due totals per account.
2. After each flow (originate, disburse, pay, reverse, early settle, restructure, write-off, EOD) an invariant test SHALL assert debits equal credits and the ledger equals the account totals.
3. The reconciliation over a full lifecycle SHALL show zero drift.

### Requirement 4: EOD isolation
**User Story:** As an operator, I want one bad account not to block the batch, so that the rest are processed on time.

#### Acceptance Criteria
1. WHEN an account fails during `Execute` THEN the system SHALL continue with the remaining accounts.
2. WHEN the batch ends THEN the system SHALL return an aggregated error listing each failed account ID and reason.
3. WHEN `POST /eod/calculate` or the consumer runs twice for the same date THEN interest, penalties and statements SHALL NOT be applied twice.
4. WHEN the consumer fails a message THEN it SHALL follow the DLQ policy and SHALL NOT drop the message.

### Requirement 5: Reliable events
**User Story:** As a downstream consumer, I want consistent events delivered at least once, so that integrations stay correct.

#### Acceptance Criteria
1. WHEN a statement is issued or a drawdown is authorized THEN the event SHALL be a domain event converted by the outbox mapper, not hand-built JSON.
2. WHEN the mapper has no mapping for an event THEN the transaction SHALL roll back with an explicit error.
3. WHEN a publish fails THEN the relay SHALL retry with exponential backoff up to a maximum attempt count, then mark the event dead.
4. WHEN a retry succeeds THEN the event SHALL be published once with a stable message ID usable for deduplication.
5. Event payload fields that exist today SHALL remain compatible, or the change SHALL be documented in the webhook guide.
