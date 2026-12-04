# Design: Ledger Integrity and EOD Resilience

Read with `requirements.md`. Depends on `security-fixes` (safety-net tests, tenant-scoped repositories). Paths are under `lending-engine-core/`.

## What the code does today (verified)
- `BuildJournalEntryIfNeeded` creates one entry with one debit and one credit line per transaction, when `EnableJournalEntries` is true and both GL codes are set.
- Mapped types: disbursement, repayment principal, interest and penalty and fee, interest accrual, write-off, fee charge (only when fee handling is capitalize), reversal. Everything else returns nil, including penalty accrual, overpayment and any other type.
- Penalty and fee income are credited only when paid (cash basis). Interest is accrued (DR receivable, CR income) and then cleared on payment (DR cash, CR receivable). So the penalty and fee treatment may be a deliberate cash-basis choice, not an omission. The product has a `PenaltyBookingType` field, which may control this. The audit must read how it is used before any change.
- The reversal use case writes one REVERSAL transaction for the full payment amount and posts it as cash against principal portfolio, whatever components the payment covered.
- `POST /transactions` inserts a transaction and its journal entry and changes nothing on the account.
- `CalculateEODUsecase.Execute` returns on the first account error. Each account runs in its own database transaction.
- `STATEMENT_ISSUED` and `ACCOUNT_DRAWDOWN_AUTHORIZED` are built with `fmt.Sprintf` and `repository.BuildOutboxEvent`. Other events go through domain events and `integration.OutboxMapper`.
- The relay sets a flat retry of one minute on failure and has no maximum attempts.

## 1. Manual transactions (Requirement 1) [NEEDS OWNER DECISION]
- Option A (recommended): restrict `POST /transactions` to an allowlist of adjustment types that do not move account balances or journals the engine owns, defined after the audit lists all `TransactionType` values. Anything else returns 422. Smallest change, no duplicated balance logic.
- Option B: route the request through aggregate methods per type. Larger, and duplicates logic that already exists in the payment and disbursement flows.
- Both options keep the ledger and account totals reconcilable. The decision is recorded in `findings.md`.

## 2. Journal posting (Requirement 2)
### 2.1 Penalty and fee accrual [NEEDS OWNER DECISION]
- Option A (recommended unless accounting requires otherwise): keep cash-basis recognition for penalty and fee income. Document it in `docs/guides/gl-mapping.md`. No code change. The reconciliation (section 3) is defined accordingly: penalty and fee due amounts have no ledger counterpart until paid.
- Option B: accrual basis. Needs new GL codes (penalty receivable, fee receivable) on products and accounts, a migration to add them, posting on accrual (DR receivable, CR income) and clearing on payment (DR cash, CR receivable). Existing accounts need a defined backfill.
- Selection can follow `PenaltyBookingType` if the audit shows that it already expresses this choice.

### 2.2 Mirror reversals
- Add `JournalRepository.ListByTransactionIDs(ctx, companyID, ids)` returning entries with lines.
- In `ReversePaymentUsecase`: for each original transaction of the payment that has a journal entry, build a mirror entry with debit and credit lines swapped, linked to the new reversal transaction ID. Add a pure domain function `aggregate.BuildReversalJournalEntries(originals []entity.JournalEntry, reversalTxn)`.
- The single REVERSAL transaction record remains for the transaction list. It no longer posts its own cash-versus-principal entry, because the mirrors already cover the full amount.
- Overpayment and advance-payment transactions: the audit checks whether the cash received is journaled. If `TransactionTypeOverpayment` posts nothing, a payment with an overpayment leaves cash unrecorded. If confirmed, add a mapping (DR cash, CR a liability or the principal portfolio per overpayment handling) and record it as an owner decision.
- Tests: reverse a payment that covered principal, interest, penalty and fee; the net effect on every GL code must be zero. Partial and overpayment cases are included.

### 2.3 Balanced entries enforced in the database
- Migration `000007_journal_balance_check`: a deferred constraint trigger on `journal_lines` that, at commit, checks `SUM(debit) = SUM(credit)` for every affected `journal_entry_id`. Exact table and column names are confirmed from migration 000001 at implementation time.
- The domain function that builds entries also verifies balance and returns an error instead of nil when lines do not balance.
- A pre-migration query reports existing unbalanced entries. They are listed, not changed.

## 3. Reconciliation (Requirement 3)
- A SQL query (and a repository method `Reconcile(ctx, companyID, accountID)`) returning per account: sum of journal principal portfolio movements versus `original_principal - paid_principal` style account totals, interest receivable versus `due_interest` minus `paid_interest`, and so on. Exact formulas are fixed during implementation after confirming how each account total is maintained (including advance payment balance and write-offs).
- Exposed first as a test helper. An ADMIN and AUDITOR read-only endpoint `GET /reconciliation` is optional and only added if the owner wants it.
- Invariant test `lifecycle_invariant_test.go` runs originate, disburse, pay, reverse, early settle, restructure, write-off and EOD for each repayment structure (installment, bullet, statement) and calls both `AssertBalanced` and `Reconcile` after every step.

## 4. EOD isolation (Requirement 4)
- `Execute` loops over all accounts, collects failures into `[]EODFailure{AccountID, Err}`, and returns `errors.Join` of wrapped errors plus the failure list. Successful accounts remain committed because each has its own transaction.
- Result type: `Execute` keeps its signature `error`, and the aggregated error carries the failure list through a typed error so the controller can include account IDs in the response. `POST /eod/calculate` responds 200 with a summary (processed, failed, failures) when at least one account succeeded, and the summary reports failures explicitly.
- Run guard: migration `000008_eod_runs` creates `eod_runs(company_id, account_id, eod_date DATE, created_at, PRIMARY KEY (account_id, eod_date))`. `ExecuteForAccount` inserts `(account, date(now UTC))` with `ON CONFLICT DO NOTHING` inside the same transaction after locking the account. A conflict means already processed, so it returns without changes. A rollback removes the row, so a failed run can be retried.
- Check before building this: the UI has an EOD time-travel simulator. If it calls EOD with different dates, the guard keys on the passed date, which keeps that working. If it relies on re-running the same date, the guard needs a bypass flag for simulation companies. The audit confirms this.
- Consumer: review `cmd/consumer/main.go` and `pkg/rabbitmq/dlq.go`. A message that fails is rejected to the DLQ with the failure reason in a header and never silently acknowledged. Poison messages (bad JSON) go to the DLQ immediately without retry.

## 5. Events and outbox (Requirement 5)
- New domain events in `domain/event/`: `StatementIssued{AccountID, StatementID, StatementDate, DueDate, occurredAt}` and `DrawdownAuthorized{AccountID, DrawdownID, Amount, occurredAt}`. No JSON tags, per the existing rules.
- The aggregate raises them: `AuthorizeDrawdown` raises `DrawdownAuthorized` after validating. For statements, the raising happens where the statement is generated (`GenerateBillingStatement` call site in EOD, or inside the method).
- `integration.OutboxMapper` gets two mappers. They must produce the same event types as today (`STATEMENT_ISSUED`, `ACCOUNT_DRAWDOWN_AUTHORIZED`) and the same payload field names (`statement_id`, `account_id`, `statement_date`, `due_date`; `drawdown_id`, `account_id`, `amount`, `status`). The drawdown amount stays a JSON number until the decimal migration decides the string format. A test compares the new payloads with the old hand-built JSON.
- The use cases switch to `dispatchEvents`. The remaining `repository.BuildOutboxEvent` call sites are removed.
- Relay changes in `worker/outbox_relay.go`:
  - Backoff: `delay = min(base * 2^attempts, cap)` with jitter. Suggested base 30 seconds, cap 1 hour, maximum 10 attempts. Values are configurable.
  - On exceeding the maximum, mark the event `DEAD` and log it.
  - Publish with `MessageId = event.ID` (already set) so consumers can deduplicate.
  - Check `FetchPending` locking: `SKIP LOCKED` needs to run in the same transaction that updates the status. If the relay selects, commits, and then publishes, two relay instances can still publish the same row. Confirm in the audit and fix with a claim update (`status = 'PROCESSING'`, `locked_at`) if needed.
- Migration `000009_outbox_retry` adds `attempts INT NOT NULL DEFAULT 0`, `last_error TEXT`, and the `DEAD` status if the existing columns do not already cover them. Exact columns are confirmed from `outbox_event.go` and migration 000001.
- Webhook delivery in `internal/pkg/module` has its own outbox processor. Apply the same backoff review there during the audit and record it as a finding if it differs.

## Testing strategy
- Unit: reversal mirror builder, balanced-entry validation, backoff calculation with an injectable clock, mapper payload equality.
- Integration: lifecycle invariants, EOD with one poisoned account, run-twice test for one date, relay retry using a fake publisher that fails then succeeds, dead status after the maximum attempts.
- Database: migration up and down tests on a scratch database, and a test that an unbalanced insert fails at commit.

## Risks
- Journal policy changes alter the GL for new transactions. They must not rewrite history. Old entries are never edited.
- The EOD run guard changes behavior for repeated same-date runs on purpose. Release note required.
- Event payload changes can break webhook consumers. The compatibility test prevents it.
