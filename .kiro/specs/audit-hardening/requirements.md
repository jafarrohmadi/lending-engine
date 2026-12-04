# Requirements: Audit Hardening (Core Engine, Platform Security, UI & Demo Apps)

## Introduction
Addresses the remaining Critical/High findings and follow-up regressions discovered after the `ledger-and-eod` (F-53) pass across `lending-engine-core`, `lending-engine-ui`, `apps/`, and deployment configuration.

Depends on: `security-fixes`, `decimal-migration`, `ledger-and-eod`.

## Requirements

### Requirement 1: Core Engine State & Restructure Integrity (F-54, F-55, F-56, F-57, F-59, F-60)
**User Story:** As a lending operator, I want payments, reversals, EOD, disbursements, and restructures to enforce account state invariants and never double-count balances or schedules.

#### Acceptance Criteria
1. WHEN a payment is recorded against an account in `PENDING`, `CLOSED`, `WRITE_OFF`, or `FROZEN` state THEN the engine SHALL reject the payment with an explicit error and write nothing.
2. WHEN an account is restructured THEN old unpaid schedules SHALL have their `Due*Amt` zeroed and marked `RESTRUCTURED`, `CalculateDue` SHALL NOT resurrect `RESTRUCTURED` schedules to `LATE`, `UpdateDueAmounts` SHALL skip `RESTRUCTURED` schedules, `ReamortizationStrategyLastInstallment` SHALL compute `prevPMT` before marking old schedules `RESTRUCTURED`, and `capNewScheduleInterest` SHALL NOT double-count replaced schedules' unpaid `DueInterest`.
3. WHEN `CreditAccount.BeginEOD` compares `now` against `LastAccountAppraisalDate` THEN both timestamps SHALL be normalized to UTC before truncating to midnight.
4. WHEN two concurrent requests attempt to reverse the same payment THEN only one SHALL succeed; the second SHALL see `REVERSED` after acquiring row locks (`account` then `payment` `FOR UPDATE`).
5. WHEN a loan is disbursed THEN `DuePrincipal` and `DueInterest` SHALL be initialized via `UpdateDueAmounts(schedules)`.
6. WHEN EOD runs on `PENDING`, `CLOSED`, or `WRITE_OFF` accounts THEN it SHALL skip accruals without error; early settlement SHALL reject `STATEMENT_BASED` accounts.

### Requirement 2: Worker Bootability & Funding Concurrency (F-58, F-61, F-62)
**User Story:** As an SRE, I want `cmd/cron` and `cmd/consumer` to boot cleanly without HTTP router dependencies, and funding allocations to be concurrency-safe.

#### Acceptance Criteria
1. WHEN `cmd/cron` or `cmd/consumer` starts THEN Fx dependency injection SHALL succeed without requiring `routes.V1Router` or `*chi.Mux`, and a nil RabbitMQ connection SHALL fail gracefully instead of panicking.
2. WHEN disbursements or repayments update funding sources concurrently THEN rows SHALL be locked with `FOR UPDATE`, `allocation_percentage` SHALL be persisted, and `HasAvailableCapacity` SHALL be checked.
3. WHEN a manual `FEE_CHARGE` transaction is created THEN `PostJournalEntryIfNeeded` SHALL NOT debit `GLPrincipalPortfolioCode` for `CREDIT` entries.

### Requirement 3: Auth, Tenant Isolation, Webhook Outbox & HTTP Hardening (F-63, F-64, F-65, F-66, F-67, F-68)
**User Story:** As a security engineer, I want unauthenticated traffic not to hit Postgres, JWT refresh to re-check user status/role, collection cases to enforce tenant ownership, and webhooks to respect active/event filters safely.

#### Acceptance Criteria
1. WHEN `RequireAuth` receives a Bearer token THEN it SHALL verify the JWT signature (`VerifyJWT`) BEFORE checking `tokenRevoked` in DB/cache.
2. WHEN `/api/v1/auth/refresh` is called THEN it SHALL re-query the `users` table to verify `status = 'ACTIVE'` and mint the new token with current `role` and `company_id`.
3. WHEN `POST /api/v1/collections` is called THEN the usecase SHALL verify that `account_id` belongs to `cmd.CompanyID`.
4. WHEN `ProcessOutboxUsecase` delivers webhooks THEN it SHALL only send to `is_active = true` endpoints subscribed to the event type, bound `resp.Body` reads with `io.LimitReader`, mark `PROCESSED` only when all targeted endpoints succeed, and prevent infinite `PROCESSING` crash loops by bounding retries.
5. WHEN a chunked HTTP request (`ContentLength == -1`) arrives THEN `rest.BindJSON` SHALL decode the JSON body instead of skipping it, and `IdempotencyWithStore` SHALL include `RawQuery` in its request fingerprint and set `r.ContentLength`.
6. `CompanyRepository.GetByID` SHALL select explicit columns matching `aggregate.Company`, `http.Server` SHALL configure read/write/idle timeouts, `NewPostgresDatabase` SHALL close the pool on `OnStop`, and `scripts/init-prod-env.py` SHALL default `SEED_DEMO_USERS=false`.

### Requirement 4: Frontend UI & Demo Apps Contract Alignment and Security (F-69, F-70, F-71, F-72)
**User Story:** As a console user and integrator, I want Live Core sync, mutations, simulator, and demo apps to match backend JSON contracts and be free of XSS and hardcoded admin credentials.

#### Acceptance Criteria
1. WHEN Live Core syncs journals and collection cases THEN `coreApiClient.ts` SHALL map `account_id`, `gl_account_code`, `entry_type`, `amount`, `dpd_bucket`, `assigned_amount`, and `assigned_agent_id`, and fetch account schedules so KPIs and servicing actions work.
2. WHEN `App.tsx` and `SimulatorView.tsx` call `early-settle`, `drawdowns/{id}/settle`, `transactions`, `collections`, and `/public/v1/*` THEN request payloads SHALL match backend DTOs.
3. WHEN `apps/bnpl-checkout` and `apps/vcc-corporate` render API traces or schedules THEN all dynamic values SHALL be HTML-escaped (no DOM XSS), valid backend enums (`INSTALLMENT_BASED`, `DECLINING_BALANCE`) SHALL be sent, and `/disburse` errors SHALL be handled.
4. `LoginPage.tsx` and `PlatformViews.tsx` SHALL NOT pre-fill the hardcoded `lending123` password, mobile navigation SHALL respect `ROLE_ALLOWED_TABS`, `handleLogout` SHALL clear in-memory tenant data, `LoanDetailPage` OJK cap ratio SHALL use total accumulated non-principal cost, `addMonths` SHALL clamp month-end dates, and `utils/money.ts` SHALL handle out-of-range numbers safely.
