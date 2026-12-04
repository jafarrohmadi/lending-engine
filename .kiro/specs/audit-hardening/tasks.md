# Tasks: Audit Hardening (F-54 to F-72)

Prerequisite: `ledger-and-eod` (F-53) complete.

## Batch 1 — Core Engine Backend
- [x] 1. F-54: Add account state guard to `RecordPaymentUsecase` (`PENDING`, `CLOSED`, `WRITE_OFF`, `FROZEN`) + `ErrInvalidAccountState` (422)
- [x] 2. F-55: Fix `Restructure` (`firstUnpaid` order, zero old `Due*Amt`, `CalculateDue`/`UpdateDueAmounts` skip `RESTRUCTURED`, OJK cap double-count, `RestructureUsecase` zero-fee guard) + unit test
- [x] 3. F-56: Normalize `BeginEOD` timestamps to UTC + unit test
- [x] 4. F-57: Lock payment row (`GetByIDForUpdate`) in `ReversePaymentUsecase` + mock & test update
- [x] 5. F-58: Export `CoreModule` without HTTP routes in `core_engine` & `module` so `cmd/cron` & `cmd/consumer` boot cleanly + nil `rabbitConn` guard
- [x] 6. F-59: Call `UpdateDueAmounts(schedules)` on disbursement
- [x] 7. F-60: Guard EOD against `PENDING`/`CLOSED`/`WRITE_OFF` and reject `STATEMENT_BASED` in `EarlySettlementUsecase`
- [x] 8. F-61: Funding source `FOR UPDATE`, persist `allocation_percentage`, fix new-source percentage, enforce `HasAvailableCapacity`
- [x] 9. F-62: Mirror `FEE_CHARGE` `CREDIT` journal direction (`DR FeeIncome / CR PrincipalPortfolio`) on `CAPITALIZE` accounts

## Batch 2 — Platform, Auth, Webhook & Infra
- [x] 10. F-63: Move `VerifyJWT` before `tokenRevoked` in `RequireAuth`, re-validate user in DB in `HandleRefresh`, set `SEED_DEMO_USERS=false` in `scripts/init-prod-env.py`
- [x] 11. F-64: Verify `account_id` belongs to `company_id` atomically in `CollectionRepository.CreateCase`
- [x] 12. F-65: Fix `ProcessOutboxUsecase` (`is_active`, `events` filter, `io.LimitReader`, all-endpoints-succeeded check, poison-row `PROCESSING` retry cap)
- [x] 13. F-66: Fix `pkg/rest/binder.go` chunked bodies, `CompanyRepository.GetByID` columns, `server.go` timeouts, `postgres.go` `OnStop`
- [x] 14. F-67: Include `RawQuery` (`RequestURI`) in idempotency fingerprint & restore `r.ContentLength`
- [x] 15. F-68: Fix `pkg/rabbitmq/dlq.go` DLQ loop

## Batch 3 — Frontend UI & Demo Apps
- [x] 16. F-69: Fix `coreApiClient.ts` Live Core Sync (journals, collections, schedules fetch, `BULLET_REPAYMENT`) & `sandboxEngine.ts` empty-schedules guard
- [x] 17. F-70: Fix API payload mismatches in `App.tsx` (`early-settle`, `drawdowns/settle`, `transactions`, `collections`) and `SimulatorView.tsx` (`/public/v1/*` + `extraPaymentSim` math)
- [x] 18. F-71: Fix DOM XSS, enum values, `/disburse` error handling, and `?company_id=` in `apps/bnpl-checkout/index.html` and `apps/vcc-corporate/index.html`
- [x] 19. F-72: Remove hardcoded `lending123` in `LoginPage.tsx` & `PlatformViews.tsx`, mobile RBAC nav, `handleLogout` state reset, `LoanDetailPage` OJK ratio, `format.ts` `addMonths`, `utils/money.ts` scientific notation bounds
- [x] 20. Verification: `go vet ./...`, `go test ./...`, `npx tsc --noEmit`, `npm run build`

## Batch 4 — Follow-up Core Logic Fixes (F-73 to F-77)
- [x] 21. F-73: Attach `SEPARATE_BILLING` restructure fee to `newSchedules[0].DueFeeAmt` and reconcile `UpdateDueAmounts`
- [x] 22. F-74: Deduct in-cycle `totalPayments` from `Due*Amt` in `GenerateBillingStatement` (waterfall order)
- [x] 23. F-75: Call `CheckForDefault` right after `LateDetection` / `LateDetectionStatement` before EOD accruals
- [x] 24. F-76: Fix `SimulateExtraPayment` `FLAT` `REDUCE_INSTALLMENT` re-amortization & `simComputePMT` rate consistency
- [x] 25. F-77: Restore `OVERDUE` state and `DaysPastDue` in `BillingStatement.UnwindAllocation` when `DueDate` has passed
