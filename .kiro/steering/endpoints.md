# Endpoint map (read from code, not from docs)

All `/api/v1/*` routes pass through, in order: `RequireAuth`, `AuditLog`, `Tenant`, `Idempotency`.
Controllers use `rest.BindJSON`, which injects `CompanyID` and `IdempotencyKey` from the request context into the request struct, then validates.
Errors go through `exception.HandleError`, which matches on error strings. Unknown errors become a generic 500.

## Middleware behavior
- **RequireAuth**: if `AUTH_REQUIRED=true` or `APP_ENV=production`, a Bearer JWT is mandatory. Otherwise a request with no `Authorization` header passes with no identity. With a token: revocation check (in-memory map, loaded from `revoked_tokens` at startup), HS256 verify, tenant check (non-ADMIN token company must equal `X-Company-Id`; if the header is missing it is filled from the token), then role check.
- **Roles** (`middleware.Authorized`, table in `rbac.go`): ADMIN all. Any role may GET, log out and refresh. AUDITOR cannot mutate. RISK may mutate freeze, unfreeze, write-off, restructure and collections routes. OPS may mutate every listed route except write-off, companies, webhooks, funding and auth/register. A mutation with no table line is ADMIN only.
- **Tenant**: company comes from `X-Company-Id`, else env `DEFAULT_COMPANY_ID`, else 400.
- **Idempotency**: POST, PATCH, PUT and DELETE require `X-Idempotency-Key` (400 if missing). The key is only put in context.

## Core engine endpoints (`internal/pkg/core-engine/init.go`)
| Method and path | Usecase | What it does |
|---|---|---|
| POST `/credit-accounts` | Originate | Loads the product by `credit_product_id`, rejects simulation products (422), snapshots all product terms into a new `CreditAccount`, inserts it. No schedule, no ledger entry, no event. Returns 201. |
| GET `/credit-accounts` | ListAccounts (raw sqlx in controller) | Latest 200 accounts for the company. |
| GET `/credit-accounts/{id}` | GetAccount | Account detail. |
| POST `/credit-accounts/{id}/disburse` | DisburseLoan | Lock account, `account.Disburse` returns a disbursement transaction and schedules. Saves schedules, transaction, journal entry (DR portfolio, CR cash), wires funding allocation, updates account, writes outbox events. |
| PATCH `/credit-accounts/{id}/freeze` and `/unfreeze` | FreezeAccount | Aggregate `Freeze` or `Unfreeze`. No outbox event. |
| POST `/credit-accounts/{id}/write-off` | WriteOff | `account.WriteOff`, then a WRITE_OFF transaction for `DuePrincipal`, journal (DR bad debt, CR portfolio), outbox. |
| GET `/credit-accounts/{id}/schedule` | ListSchedules | Installment schedule. |
| POST `/credit-accounts/{id}/payments` | RecordPayment | Lock account. STATEMENT products use `ProcessStatementPayment`, others use `ProcessInstallmentPayment` (FIFO waterfall). Saves updated schedules or statements, one transaction per component with a journal entry each, a `Payment` row, overpayment handling, closure check, funding repayment wiring (principal), `RecordRepaymentApplied` event, outbox. |
| GET `/credit-accounts/{id}/payments` | ListPayments | Payments for the account. |
| POST `/payments/{id}/reverse` | ReversePayment | Payment must be COMPLETED. Locks the account, reverses schedule or statement allocations, reopens a CLOSED account to ACTIVE, writes one REVERSAL transaction for the full amount (with journal), marks the payment REVERSED, unwinds funding, emits `PaymentReversed`. |
| POST `/transactions` | CreateTransaction | Manual ledger transaction on an account. Posts a journal entry if the type has a mapping. No outbox. Does not change account balances. |
| GET `/credit-accounts/{id}/transactions` | ListTransactions | Ledger transactions. |
| GET `/credit-accounts/{id}/statements` | ListStatements | Billing statements (revolving cards). |
| POST `/funding` | CreateFundingSource | Creates a funding source with a facility limit. Disbursement fails with `ErrNoFundingSourceRegistered` if none exists for the currency. |
| POST `/eod/calculate` | CalculateEOD | Runs EOD for all active accounts synchronously, using `time.Now()`. Stops at the first failing account. |
| GET `/journal-entries` | Journal | Query params `company_id` (required) and `account_id` (optional). |
| POST `/credit-accounts/{id}/drawdowns/authorize` | Drawdown.Authorize | Body `{amount}` as a decimal string (`decimal.JSONAmount`; a JSON number is still accepted during the transition). `account.AuthorizeDrawdown` reserves limit, returns a drawdown ID. Outbox event goes through the mapper. |
| POST `/credit-accounts/{id}/drawdowns/{drawdown_id}/settle` | Drawdown.Settle | Body `{amount}` or `{settlement_amount}`. `account.SettleDrawdown` returns a transaction; saved with journal, funding wiring, outbox. |
| GET `/credit-accounts/{id}/early-settlement-quote` | EarlySettlement.GetQuote | Outstanding principal, interest, fees, penalties, interest waiver, total. Runs in a read-write transaction without locking. |
| POST `/credit-accounts/{id}/early-settle` | EarlySettlement.Execute | Recomputes the quote, creates a Payment for the total, writes repayment transactions with journals, updates schedules, funding, event `EARLY_SETTLEMENT`. |
| POST `/credit-accounts/{id}/restructure` | Restructure | Optionally overrides reamortization strategy and fee handling on the account, calls `account.Restructure` (new rate, installments, fee), saves a FEE_CHARGE transaction when a fee is given, updates old schedules, creates new ones, outbox. |

## Public, no auth (`/public/v1/*`, mounted on the root router)
POST `/calculate`, `/simulate-extra-payment`, `/compare-tenors`. Stateless calculators backed by `PublicCalculationUsecase`, `simulate_extra_payment_usecase`, `compare_tenors_usecase` and the `analysis` package. They must not touch the database. Controller file is ~1750 lines and not yet read in detail.

## Module endpoints (`internal/pkg/module/init.go`)
POST `/companies`; POST, GET `/products`, GET `/products/{id}`; POST, GET `/collections`, GET `/collections/{id}`, POST `/collections/{case_id}/actions`; POST `/webhooks`. Not yet read in detail.

## Auth endpoints (`internal/pkg/auth/handler.go`)
POST `/api/v1/auth/login` (public, per-IP rate limit, bcrypt), POST `/auth/register` (auth required, OPS blocked), GET `/auth/me`, POST `/auth/refresh`, POST `/auth/logout` (inserts the token hash into `revoked_tokens` and the in-memory map). These are registered on the root router, so they skip the Tenant and Idempotency middleware.

## Other
GET `/health`, GET `/docs`, `/scalar`, `/docs/openapi.yaml` (unless `ENABLE_API_DOCS=false`).

## Known gaps found while tracing
Most of the original list is fixed; see `.kiro/specs/security-fixes/findings.md` ("Resolution") and
`lending-engine-core/docs/release-notes/bugfix-pass.md`. Current behaviour worth knowing:
- Every mutating call needs `X-Idempotency-Key`; repeats replay the first response (409 while running, 422 if the request differs).
- Repositories filter by the company in the context (`pkg/tenant`); a record of another company is a 404. Background jobs use `tenant.WithSystemScope`.
- Authentication is on unless `AUTH_REQUIRED=false` (never in production). RBAC uses the anchored policy table in `api/middleware/rbac.go`; a mutation without a line is ADMIN only (walk tests fail on a new route without one).
- Drawdowns are persisted (`credit_drawdowns`); settle needs an AUTHORIZED hold.
- `POST /transactions` accepts only `FEE_CHARGE` and does not change balances.
- Interest: the schedule is what the borrower owes; EOD books earned schedule interest without changing it (F-17). Early settlement charges interest earned to date (F-16). Write-off clears principal, recognised interest, penalty and fee (F-22). Ledger transactions carry `created_by` (F-23). Production refuses to start with the well-known demo password (F-12).
- Done: decimal arithmetic (F-27), interest semantics (F-16, F-17), write-off amount (F-22).
- Done: F-42 minimum payment from the product (account snapshot, migration 000012). Overpayments are journaled (F-47, `gl_advance_payment_code`, migration 000013). `PenaltyBookingType` CHARITY is stored but not used when posting.
