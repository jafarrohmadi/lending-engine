# Design: Audit Hardening (F-54 to F-72)

Read with `requirements.md`.

## 1. Core Engine (`lending-engine-core/internal/pkg/core-engine/`)
- **F-54 (Payment state guard):** In `RecordPaymentUsecase.Execute`, reject accounts whose `State` is `PENDING`, `CLOSED`, `WRITE_OFF`, or `FROZEN` with a clear `ErrInvalidAccountState` error.
- **F-55 (Restructure integrity):**
  - Capture `firstUnpaid` before marking existing unpaid schedules `RESTRUCTURED`.
  - Zero `DuePrincipalAmt`, `DueInterestAmt`, `DueFeeAmt`, `DuePenaltyAmt` on schedules marked `RESTRUCTURED`, and call `c.UpdateDueAmounts(schedules)` before `capNewScheduleInterest(newSchedules)` so old unpaid `DueInterest` does not consume OJK cap headroom.
  - Guard `InstallmentSchedule.CalculateDue` with `if s.IsFullyPaid() || s.State == string(valueobject.ScheduleStateRestructured) { return }`.
  - Guard `CreditAccount.UpdateDueAmounts` to skip `ScheduleStateRestructured`.
  - In `RestructureUsecase.Execute`, only create `FEE_CHARGE` when `feeVal.IsPositive()`.
- **F-56 (`BeginEOD` UTC normalization):** Convert both `now` and `*c.LastAccountAppraisalDate` via `.UTC()` before building midnight `time.Date(..., time.UTC)`.
- **F-57 (`ReversePaymentUsecase` locking):** Add `GetByIDForUpdate(ctx, id)` to `PaymentRepository`. In `ReversePaymentUsecase.Execute`: read `payment` to get `AccountID`, lock account via `AccountRepo().GetByIDForUpdate`, then lock payment via `PaymentRepo().GetByIDForUpdate` and re-check `payment.Status != PaymentStatusCompleted`.
- **F-58 (`cmd/cron` & `cmd/consumer` bootability):** Wrap route registration params in `fx.In` with `optional:"true"` for `V1Router` and `*chi.Mux`; skip registration when nil. Guard `rabbitConn == nil` in `cmd/cron/main.go` and `cmd/consumer/main.go`.
- **F-59 (Disbursement `Due*` init):** Call `account.UpdateDueAmounts(schedules)` in `DisburseLoanUsecase.Execute` after generating schedules.
- **F-60 (EOD & Early Settlement guards):** Skip `PENDING`/`CLOSED`/`WRITE_OFF` in `CalculateEODUsecase.ExecuteForAccount`; reject `STATEMENT_BASED` in `EarlySettlementUsecase.Execute`.
- **F-61 (Funding concurrency & persistence):** Add `FOR UPDATE` in `ListSourcesByCompanyAndCurrency` / `GetSourceByID`, persist `allocation_percentage` in `UpdateAllocation`, fix new-source `AllocationPercentage` (`allocAmt / totalAfter`), and check `HasAvailableCapacity` before allocating.
- **F-62 (Manual `FEE_CHARGE` GL):** In `journal_posting.go`, only post `DR PrincipalPortfolio / CR FeeIncome` when `txn.EntryType == DEBIT`.

## 2. Platform, Auth, Outbox & Infra
- **F-63 (Auth):** Move `VerifyJWT(rawToken)` before `tokenRevoked` in `api/middleware/auth.go`. In `HandleRefresh`, query `users` by `claims.UserID` to verify `status = 'ACTIVE'` and refresh `Role`/`CompanyID`. Set `SEED_DEMO_USERS=false` in `scripts/init-prod-env.py`.
- **F-64 (Collections IDOR):** In `CreateCollectionCaseUsecase.Execute`, verify `account_id` belongs to `cmd.CompanyID` via `CollectionRepo().AccountBelongsToCompany(ctx, cmd.CompanyID, cmd.AccountID)` (or `SELECT 1 FROM credit_accounts WHERE id = $1 AND company_id = $2`).
- **F-65 (Webhook Outbox):**
  - Filter `AND is_active = true` in `WebhookRepository.ListByCompanyID`.
  - Filter by `ep.Events` in `ProcessOutboxUsecase` (empty `Events` = subscribe all; non-empty = must match `event.EventType`).
  - Limit response body read to 64 KiB via `io.LimitReader(resp.Body, 64*1024)`.
  - Mark `PROCESSED` only when `successCount == len(matchedEndpoints)` (and `len(matchedEndpoints) == 0` marks `PROCESSED` as before).
  - Add `AND retry_count < $2` to the `PROCESSING` recovery clause in `ListPendingEvents`, and increment `retry_count` when claiming stale `PROCESSING` rows so poison rows cannot loop forever.
  - Use `*time.Time` for `NextRetryAt` in `module/repository/outbox_event.go` and `core-engine/repository/outbox_event.go`.
- **F-66 (HTTP/DB/Repo hygiene):**
  - `pkg/rest/binder.go`: Decode when `r.Body != nil && r.ContentLength != 0` (handling `EOF` gracefully).
  - `company_repository.go`: Replace `SELECT *` with explicit columns `id, name, status, created_at`.
  - `server.go`: Set `ReadHeaderTimeout: 10s`, `ReadTimeout: 30s`, `WriteTimeout: 60s`, `IdleTimeout: 120s`.
  - `postgres.go`: Register `fx.Lifecycle` `OnStop` hook to close `db`.
  - `CreateCompanyController` & `CreateCollectionActionController`: Use `rest.BindJSON`.
- **F-67 (Idempotency):** Include `r.URL.RawQuery` in `fingerprint(...)` and set `r.ContentLength = int64(len(body))` after restoring `r.Body`.
- **F-68 (DLQ & Caddyfile):** Fix `pkg/rabbitmq/dlq.go` to route dead-lettered messages to `<queue>.dlq` instead of back to `exchangeName`/`routingKey`; tighten `Caddyfile`.

## 3. Frontend UI (`lending-engine-ui`) & Demo Apps (`apps/`)
- **F-69 (Live Core Sync):** Map `JournalEntry.account_id`, `JournalLine.gl_account_code`/`entry_type`/`amount`; map `CollectionCase.account_id`/`dpd_bucket`/`assigned_amount`/`assigned_agent_id`; fetch `/api/v1/credit-accounts/{id}/schedules` during `syncLiveCoreData`; fix `BULLET_REPAYMENT` enum; guard `applyPaymentToAccount` when `schedules.length === 0`.
- **F-70 (Payload contracts & Simulator math):** Align `early-settle`, `drawdowns/{id}/settle`, `POST /api/v1/transactions`, `POST /api/v1/collections`, and `SimulatorView` `/public/v1/*` payloads; fix `extraPaymentSim` not to add one-time `feeDue` every month.
- **F-71 (Demo apps XSS & enums):** Add `escapeHtml` in `bnpl-checkout` & `vcc-corporate`, fix `INSTALLMENT_BASED` / `DECLINING_BALANCE`, check `/disburse` status, remove `?company_id=` in `vcc-corporate`.
- **F-72 (UI auth, RBAC, formatting, money):** Clear pre-filled `lending123` in `LoginPage.tsx` & `PlatformViews.tsx`, filter mobile nav by `ROLE_ALLOWED_TABS`, reset state on `handleLogout`, sync on reload in `LIVE_API` mode, fix `LoanDetailPage` OJK cap ratio, fix `addMonths` clamping, guard `utils/money.ts` against non-safe/huge numbers.
