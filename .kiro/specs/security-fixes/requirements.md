# Requirements: Security Fixes

## Introduction
Closes the tenant isolation, identity, authentication and idempotency gaps found while tracing the core API (see `.kiro/steering/endpoints.md`, "Known gaps"). It also covers the baseline, the audit that confirms or rejects each finding, and the safety-net tests. It changes API behavior and adds a migration.

Out of scope: ledger posting rules and EOD (spec `ledger-and-eod`), money type (spec `decimal-migration`).

Source plan tasks: 1, 2, 3, 4, 5, 6, 7, and the UI and demo app changes that follow from them (task 11).

## Requirements

### Requirement 1: Baseline and audit register
**User Story:** As the maintainer, I want a recorded baseline and a findings register, so that every fix can be traced to a confirmed problem.

#### Acceptance Criteria
1. WHEN the baseline is run THEN the system SHALL record the results of `go build ./...`, `go vet ./...`, `go test ./... -count=1`, `go test -race`, and `scripts/smoke-test.sh` in `.kiro/specs/security-fixes/baseline.md` without changing any code.
2. WHEN the audit is complete THEN `.kiro/specs/security-fixes/findings.md` SHALL list each finding with ID, severity, file and line, reproduction, proposed fix and status.
3. WHEN a finding is an accounting or product policy question THEN it SHALL be marked "needs owner decision" and SHALL NOT be fixed before the owner confirms.
4. WHEN a suspected finding cannot be reproduced THEN it SHALL be marked rejected with the reason.

### Requirement 2: Safety-net tests
**User Story:** As the maintainer, I want tests that lock current correct behavior, so that fixes cannot silently break it.

#### Acceptance Criteria
1. WHEN the safety-net suite is run on unchanged code THEN it SHALL pass.
2. The suite SHALL include golden tests for schedule generation, the payment waterfall, interest and penalty accrual, and the OJK cap.
3. The suite SHALL include a helper that fails when any journal entry's debits do not equal its credits.
4. The suite SHALL include an integration harness against Postgres with two seeded tenants.

### Requirement 3: Tenant isolation
**User Story:** As a company, I want my accounts, payments and ledger to be unreachable by other companies, so that my data stays private and unmodified.

#### Acceptance Criteria
1. WHEN a request carries an account, payment, schedule, transaction, statement or funding ID that belongs to another company THEN the system SHALL return 404 and SHALL NOT read or change the record.
2. WHEN repositories load or lock an account or payment THEN the query SHALL include the company ID.
3. WHEN `GET /journal-entries` is called THEN the system SHALL use the tenant from the request context.
4. IF the `company_id` query parameter differs from the tenant AND the role is not ADMIN THEN the system SHALL return 403.
5. WHEN `POST /transactions` names an account of another company THEN the system SHALL reject it and write nothing.
6. WHEN EOD runs from the consumer or cron THEN the system SHALL use each account's own company ID.
7. WHEN a same-tenant request is made THEN existing behavior SHALL be unchanged.

### Requirement 4: Identity on the ledger
**User Story:** As an auditor, I want every ledger entry to record who acted, so that actions are attributable.

#### Acceptance Criteria
1. WHEN an authenticated request creates a transaction THEN the transaction author SHALL be the token's user ID.
2. WHEN a system process such as EOD creates a transaction THEN the author SHALL be "SYSTEM".
3. The user ID SHALL be stored in context through a typed key and getter, not `ctx.Value("user_id")`.

### Requirement 5: Authentication and authorization defaults
**User Story:** As an operator, I want the API to deny by default, so that a missing setting does not expose it.

#### Acceptance Criteria
1. WHEN `AUTH_REQUIRED` is unset THEN requests without a valid token SHALL receive 401.
2. WHEN `AUTH_REQUIRED=false` is set explicitly THEN requests without a token MAY pass, and the local dev compose file SHALL set it.
3. WHEN a request path and method are checked for a role THEN the check SHALL match exact routes, not path substrings.
4. A role x route x method test SHALL cover ADMIN, OPS, RISK and AUDITOR on every registered route.
5. WHEN default seeded users, default passwords or the dev signing key are in use in production THEN the system SHALL refuse to start or log a startup error. (Exact behavior to confirm in design.)
6. WHEN login attempts from one IP exceed the limit THEN the system SHALL reject them with 429.

### Requirement 6: Token revocation across instances
**User Story:** As a user, I want logout to take effect everywhere, so that a stolen token stops working.

#### Acceptance Criteria
1. WHEN a token is revoked on one instance THEN another instance sharing the database SHALL reject it within 30 seconds.
2. WHEN revoked rows are past their expiry THEN the system SHALL remove them periodically.

### Requirement 7: Idempotent mutations
**User Story:** As an API client, I want retries to be safe, so that a network failure never double-posts money.

#### Acceptance Criteria
1. WHEN a mutating request arrives with a new key for a company THEN the system SHALL atomically claim the key and process the request once.
2. WHEN the same key and the same request hash arrives again after completion THEN the system SHALL return the stored status and body without re-executing.
3. WHEN the same key arrives with a different body, method or path THEN the system SHALL return 422.
4. WHEN the same key arrives while the first request is still running THEN the system SHALL return 409.
5. WHEN 20 identical payment requests are sent concurrently THEN exactly one payment SHALL be recorded.
6. The `payments` table SHALL have a unique index on `(company_id, idempotency_key)`. IF existing duplicate rows block the index THEN the migration SHALL report them rather than delete them.
7. Migration 000006 SHALL have a working down migration.
8. Expired idempotency records SHALL be cleaned up.

### Requirement 8: Client compatibility
**User Story:** As a UI or demo app user, I want the clients to keep working, so that the fixes do not break the product.

#### Acceptance Criteria
1. WHEN the UI and the BNPL and VCC apps call the API THEN they SHALL send a token (where required), an idempotency key per user action, and no `company_id` query parameter on journal calls.
2. WHEN a user double-clicks a pay action THEN the balance SHALL change once.
3. WHEN a 404 or 403 is returned THEN the UI SHALL show a clear message.
4. `tsc`, the linter and the Vite build SHALL pass.
