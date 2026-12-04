# Findings register

Audit date: 2026-12-04. Evidence levels: **confirmed** = reproduced on the running stack (compose project `lending-baseline`, script `/tmp/rp.py`), **code-read** = read in source, not yet reproduced.
Statuses: open, fixed (commit), rejected, owner (needs owner decision), deferred.
Paths are under `lending-engine-core/` unless noted.

## Critical

| ID | Finding | Evidence | Proposed fix | Status |
|---|---|---|---|---|
| F-01 | **Principal is counted twice at the first EOD.** `Disburse` sets `EodBalancePrincipal = CreditLimit` and also writes a DISBURSEMENT transaction. `CalculateEODUsecase` then adds every unprocessed DISBURSEMENT to the balance (watermark is nil). A 3,000,000 loan showed 6,000,000 after one EOD, and 10 days of interest was computed on 6,000,000 (19,726.03 instead of 9,863.01). `GenerateEarlySettlementQuote` uses this balance too. Statement accounts have the same pattern in `SettleDrawdown` (adds to balance directly and writes a DISBURSEMENT). | confirmed | Make one place own the balance. See design note D-1 | open |
| F-02 | **Payment reversal changes nothing.** Repayment transactions are created without `payment_id`, `schedule_id` or `statement_id`. `ReversePaymentUsecase` loads them with `ListByPaymentID` (empty) and `Reverse*Payment` skips transactions without a schedule or statement ID. Result: payment marked REVERSED, a REVERSAL transaction written, balances and schedules untouched. Reproduced: all `paid_*`, `due_*` and schedule rows identical before and after reversal. | confirmed | Set `payment_id` on transactions in `RecordPayment`; set `schedule_id` or `statement_id` on allocation transactions (one per schedule or statement) | open |
| F-03 | **Cross-tenant access.** Account, payment and list queries filter by id only. OPS token of company A read the account, schedule and transactions of company B and posted a payment to it (HTTP 200). | confirmed | Spec security-fixes task 4 | open |
| F-04 | **Idempotency not enforced.** Replaying `X-Idempotency-Key: pay-1` created a second payment (2 rows with the key). | confirmed | Spec security-fixes task 7 | open |
| F-05 | **Drawdown settle needs no authorization and ignores the limit.** `POST .../drawdowns/NEVER-AUTHORIZED/settle` for 900,000 succeeded twice on a 1,000,000-limit card (balance 1,800,000). No drawdown record exists (only a `drawdown_id` column on transactions), so IDs are never validated, amounts are not matched, and a settlement can be repeated. | confirmed | Persist drawdowns, require AUTHORIZED state, match amount, mark SETTLED | open |

## High

| ID | Finding | Evidence | Proposed fix | Status |
|---|---|---|---|---|
| F-06 | **`AccountRepository.Update` omits columns.** `original_principal`, `interest_rate`, `repayment_number_of_installments`, `reamortization_strategy`, `restructure_fee_handling` are never written. `original_principal` stays 0.0000 in the database for an installment loan, so (a) the OJK cap is computed as 0, which marks the account as already capped whenever the cap is enabled, so no interest or penalty accrues; (b) a restructure changes the rate and installment count in memory only and loses them; (c) drawdown settlement's `OriginalPrincipal` increase is lost. | confirmed (original_principal = 0.0000 in DB); (a),(b),(c) code-read | Add the columns to the UPDATE | open |
| F-07 | **Statement accounts: overpayment credited twice.** `ProcessStatementPayment` adds the remainder to `AdvancePaymentBalance` and writes an OVERPAYMENT transaction; `RecordPaymentUsecase` then calls `ProcessOverpayment(remaining)` which adds it again. A 100,000 payment with no statement gave advance balance 200,000 and one OVERPAYMENT transaction of 100,000. | confirmed | Remove the duplicate | open |
| F-08 | **Revolving (VCC) account `disburse` books the full credit limit as lent principal.** It writes a 1,000,000 DISBURSEMENT transaction (journal DR portfolio, CR cash, and funding allocation) for a card with nothing drawn. The EOD then adds it to the principal. | confirmed (transaction row); journal and funding code-read | For STATEMENT_BASED, create no disbursement transaction and no funding allocation at activation | open |
| F-09 | **`GET /journal-entries` takes the company from the query string** and returns 400 without it. Smoke test step 5 fails because of this (baseline). | confirmed (400); cross-tenant read code-read | Spec security-fixes task 4.7 | open |
| F-10 | **Interest accrues from the account `created_at`, not from disbursement.** First accrual covers the time the account was PENDING. | code-read; consistent with the 10-day figure | Set `LastInterestAppliedDate` at disbursement | open |
| F-11 | **Payment currency is not checked against the account currency.** A USD payment was applied to an IDR account (HTTP 200). | confirmed | Reject mismatch with 422 | open |
| F-12 | **Demo users are seeded with a known password.** Seeding runs when `APP_ENV != production` or `SEED_DEMO_USERS=true`; the password falls back to `lending123`. `docker-compose.prod.yml` and `scripts/init-prod-env.py` default `DEMO_USER_PASS` to `lending123`, and `DEPLOYMENT.md` documents it. Anyone who reads the repo can log in as ADMIN on a deployment that follows the defaults. | confirmed (login works); production default code-read | Owner decision, then startup guard (security-fixes task 5.5) | owner |

## Medium

| ID | Finding | Evidence | Proposed fix | Status |
|---|---|---|---|---|
| F-13 | **Manual `POST /transactions` accepts any type and amount.** `NOT_A_REAL_TYPE` with amount `-5` was stored (201). A manual REPAYMENT_PRINCIPAL of 500,000 was stored and changed no balance. `TransactionType.Valid()` exists and is not used. | confirmed | Validate type, entry type and positive amount; policy in ledger-and-eod task 3 | open (policy: owner) |
| F-14 | **Authorize over the limit returns 500** (`insufficient available limit` error is not mapped). | confirmed | Map to 422 | open |
| F-15 | **Early settlement ignores the `amount` field** that the request requires. The account is closed for the quote total regardless of what the caller says was paid. | code-read | Reject when the amount differs from the quote | open |
| F-16 | **Early settlement quote charges all projected future interest.** Account-level `due_interest` is the sum of `DueInterestAmt` over all schedules (including future ones, initially equal to the expected interest), so the quote includes interest for periods not yet elapsed; the waiver is computed only from the difference between expected and due, which is zero. Before the first EOD the account-level value is 0, so the quote is inconsistent in time. After disbursement the account showed `due_interest = 60,199` on day 0. | confirmed (value on day 0); quote itself code-read | Owner decision on intended semantics | owner |
| F-17 | **DECLINING_BALANCE interest is counted twice.** Schedules carry the full projected interest, and the EOD adds daily accrued interest on top of the first pending schedule's `DueInterestAmt`. After 10 days: due_interest 60,199 + 19,726 = 79,925. `business-rules.md` describes both steps, so this may be the intended design, but the sum overstates interest. | confirmed (numbers) | Owner decision | owner |
| F-18 | **EOD can create duplicate statements.** `GenerateBillingStatement` runs whenever `now.Day() == BillingCycleDate`, with no check for an existing statement for that date. A second EOD run (manual endpoint, queue redelivery) on the cycle day creates another. A cycle day of 29 to 31 never triggers in shorter months, and a missed EOD on the cycle day means no statement. | code-read | Guard by date; trigger on "cycle date passed and no statement for it" | open |
| F-19 | **Restructure input is not validated.** `newInstallments <= 0` or an empty or negative rate is accepted; with zero installments all unpaid schedules become RESTRUCTURED and no new ones are created, so the next payment closes the account. | code-read | Validate in the aggregate | open |
| F-20 | **Webhook URL is only checked with `validate:"url"`.** Delivery posts to any URL, including internal hosts (`postgres`, `rabbitmq`, link-local addresses). ADMIN only (OPS is blocked from `/webhooks`). | code-read | Resolve and reject private, loopback and link-local addresses at registration and at delivery | open |
| F-21 | **Login rate limiter keys on `X-Real-IP`.** Behind Caddy and nginx, nginx sets it to its own upstream address, so all users share one counter (10 attempts per minute in total); if the core port is reachable directly, a client can set the header itself. | code-read | Use a trusted-proxy rule | open |
| F-22 | **Write-off books only `DuePrincipal`**, not outstanding principal, interest or fees, and does not zero balances. | code-read | Owner decision | owner |
| F-23 | **Author is computed and thrown away.** `ctx.Value("user_id")` is read in four usecases and never set; the value is also never stored (`CreditTransaction` has no author field, `author` parameters are unused). Requirement 4 of the security spec assumed it was stored. | confirmed (code) | Add `created_by` to transactions, or drop the requirement. Recommend: set user ID in context and persist it in the audit log only. See D-2 | open |

## Low

| ID | Finding | Evidence | Status |
|---|---|---|---|
| F-24 | Token refresh never expires the old token and has no maximum session age. | code-read | open |
| F-25 | `HandleLogout` ignores a database error, so a revocation may exist only in memory. | code-read | open |
| F-26 | In-memory revocation map (per process), see spec security-fixes task 6. | code-read | open |
| F-27 | Float arithmetic everywhere (spec decimal-migration). Examples: `due - alloc` can leave `-0.0000`; schedules rounded to 4 places per installment so the sum may differ from the principal. | golden test `fdb8100` | fixed (see Resolution) |
| F-28 | Flat interest for `""` or YEAR period units: amount is computed for N days while due dates advance monthly. | code-read | open |
| F-29 | The OJK cap counts interest and penalty only, not fees. `interest_penalty_cap_percentage` is a fraction (1.0), but the README example uses 2.5 for `interest_rate`, which the engine reads as 250%. Docs say percent, code uses fractions. | code-read | owner |
| F-30 | `.env.yaml` committed with the local DB password and `guest:guest` RabbitMQ URL (local values). `.gitignore` ignores `.env*`, but `.env.yaml` is tracked? Verify with `git ls-files` (the earlier listing shows only `envelope.schema.json` and `init-prod-env.py`, so these are not tracked). | confirmed not tracked | rejected |
| F-31 | `scripts/smoke-test.sh` fails at step 5 (journal-entries). Same root cause as F-09. | confirmed | open |
| F-32 | Makefile, core README quick start and licence statements are stale (see steering). | code-read | open |

## Design notes
- **D-1 (F-01):** The documented model is "balance = previous balance + disbursements - principal repayments since the watermark" (`business-rules.md` section 3.1). Fix: make `Disburse` and `SettleDrawdown` not set the balance directly for the portion that a DISBURSEMENT transaction will add, and keep the balance correct between EOD runs through the watermark. Simplest consistent option: at `Disburse`, set `EodBalancePrincipal = 0` and `EodBalancePrincipalLastProcessedTransaction` to just before the transaction, so the EOD adds it exactly once; but available-limit checks and early-settlement quotes between disbursement and the first EOD then see 0. Alternative: keep the direct update and set the watermark to the transaction time so the EOD skips it. Chosen: **keep direct updates and advance the watermark** at every direct update (disburse, settle drawdown, statement-path principal repayment, overpayment principal reduction), so that the balance is always right and the EOD only picks up transactions that were not applied directly. The installment repayment path does not update the balance directly, so the EOD must keep subtracting it; transactions of that type are excluded from the watermark advance. Needs per-transaction "applied to balance" semantics. Final choice is made when writing the test.
- **D-2 (F-23):** `created_by` is not part of the ledger table. Adding it needs a migration and changes the transaction API. Recommend adding a nullable `created_by` column and populating it from the context user, since the ledger is the audit trail. Deferred to the owner because it changes the schema.

## Items checked and rejected
- "EOD accrual is not idempotent for a second run on the same date": interest has a day-difference guard (`daysPassed < 1`) and penalties have a per-schedule or per-account same-day guard, so a second run on the same date does not double-accrue. The duplicate statement case (F-18) remains. The spec requirement 4.3 in `ledger-and-eod` is narrowed accordingly.
- "Penalty and fee accrual have no journal entries": see `ledger-and-eod/design.md`. Penalty and fee income are credited on payment (cash basis). Kept as is pending owner decision.


---

# Resolution (updated after the fix pass)

Every fix below has a test that fails without it, a full regression run, and (where it touches behaviour visible through the API) a run against the live stack. Integration tests need `TEST_DB_ADMIN_DSN`; run them with `go test -tags integration ./internal/integration/...`.

## Fixed

| Findings | Commit |
|---|---|
| F-01,F-02,F-07,F-11 | `5aab181` |
| F-06 | `26d8a9f` |
| F-05,F-14 | `48bb304` |
| F-08,F-10 | `4fd1248` |
| F-03,F-09 | `647e362` |
| F-13 | `e69fc99` |
| F-04 | `3352610` |
| F-12,F-21 | `1b8f5a1` |
| F-15,F-19 | `8ff8264` |
| F-18 | `096ff0b` |
| F-33 | `7e3d0d0` |
| F-20 | `f5982b5` |
| F-34 | `6eaca51` |
| F-28 | `cd3153e` |
| STATEMENT_ISSUED and ACCOUNT_DRAWDOWN_AUTHORIZED through the mapper | `b0f6049` |
| F-39 webhook retries uncapped (overflow), no give-up, rows lost in PROCESSING; guide described a different signature | `fb641b1` |
| F-40 database accepted unbalanced journal entries (migration 000010) | `cc1a0d7` |
| F-41 000001 down migration failed (journal tables not dropped) | `9379123` |
| UI journal `company_id` query and error messages (security task 8.1) | `e249c60` |
| Revoked-token cleanup errors discarded | `c0a6991` |
| F-27 float money arithmetic (spec `decimal-migration`): wrapper, float guard, JSONAmount, domain/usecase/drawdown conversion, adapters removed | `a151753`, `0997cd3`, `f96966e`, `e3e35b9`, `10527bb`, `ff840f3` |
| Found during the decimal conversion: "unlimited" cap headroom was 999,999,999; LAST_INSTALLMENT restructure used the annual rate per period and gave every installment the same start date; funding percentages double-counted updated sources | `e3e35b9` |
| F-44 restructure `new_interest_rate` alias was float64 cut to 4 decimals (0.12345 became 0.1235) and rejected the string form that `openapi.yaml` documents | `62453a6` |
| F-45 RBAC: OPS could call any mutation not on a deny list; RISK passed on any path containing an action word. Now an anchored policy table with default deny | `3f2d5b0` |
| F-46 login limiter kept a bucket for every IP until restart | `5310006` |
| F-42 statement minimum payment fixed at 10%; now the product's `minimum_payment_percentage`, snapshotted (migration 000012); UI sent 10 and a cap of 100 | `1f7e3b9` |
| F-47 overpayments were not journaled; now Dr cash / Cr portfolio or Cr `gl_advance_payment_code` (migration 000013) | `36ee6c0` |
| F-48 OJK cap ignored scheduled installment interest, and penalty headroom counted only billed interest | `83678bf` |
| F-49 demo apps carried the OPS password in their source (security 8.2) | `c9015a8` |
| F-50 UI simulator rate products in floats (interest off by 1 rupiah at .5); percent-to-fraction via toFixed | `7092753` |
| Cross-tenant 404 over every id route through the real router (security 3.5, 4.1, 4.8) | `1ffef81` |
| F-32 Makefile (`./cmd/http`, no Redis target), core README quick start, licence statements | `de270b7`, `ca3cea2`; `make build` checked 2026-12-04 |
| F-51 principal-reducing overpayment beyond the principal owed was lost (found by the lifecycle reconciliation test) | `660dc9d` |
| F-52 EOD for an earlier business day wound days past due back | `40d5fe5` |
| F-53 EOD consumer processed messages without account or date; dead letters had no reason | `efaf31c` |
| Open (owner): `PenaltyBookingType` CHARITY is stored but not used when posting; CHARITY penalties are credited to penalty income | — |
| F-43 BNPL app read schedule fields that do not exist (amount due always 0, Pay paid the item price); demo apps send exact decimal strings | `c7182bc` |

Added during the audit and fixed in the same pass: **F-33** (reversal journal), **F-34** (webhooks never sent), the 404 mapping, RISK/AUDITOR logout and refresh returning 403, a separately-found `updated_at` bug in the webhook sender, and the failing smoke test (F-31, fixed by F-09).

## Owner decisions (2026-12-04, "approve semua" on the proposed options)

| Item | Decision |
|---|---|
| F-16 early-settlement quote | Charge interest accrued up to today only; unearned future interest is not charged |
| F-17 DECLINING_BALANCE interest | Interest comes from the schedule only; EOD does not add daily accrual on top |
| F-22 write-off | Write off all outstanding principal, interest, penalty and fee, and zero the balances |
| F-12 demo password in production | Refuse to start |
| F-23 ledger author | Add nullable `created_by` to credit transactions, filled from the token user |
| Penalty/fee recognition | Cash basis (income on payment); document in `gl-mapping.md` |
| STATEMENT_ISSUED payload | Correct the guide to the 4 fields the engine sends |
| Decimal rounding | Half-up, stored with 4 decimals; IDR displayed without decimals |
| Licence | MIT for the whole repository (core README's BUSL 1.1 section removed) |

Implemented: F-16, F-17, F-22 in `9fcfe05`; F-12 in `4e3255b`; F-23 in `f857677`; STATEMENT_ISSUED guides in `606ec0e` and `9fcfe05`; cash basis documented in `gl-mapping.md` (`9fcfe05`). The decimal rounding rule is implemented in spec `decimal-migration` (see Fixed).

Notes on the implementation:
- F-17 as worded ("EOD adds no interest") would have left DECLINING_BALANCE loans with no interest income in the ledger, as FLAT loans had all along. EOD therefore still books the scheduled interest as it is earned (pro rata per day over each installment period) without changing the bill. FLAT loans now recognise income too.
- Accounts already accrued under the old rule have more interest recognised than earned; EOD posts nothing for them until earned interest catches up. Their borrowers were billed the extra daily interest on their schedules; that billing is not reversed automatically.
- The OJK cap is applied to penalty accrual; scheduled interest is fixed at disbursement and is not capped there (unchanged behaviour).
- F-12: the demo apps sign in with `lending123`; on a production deployment that seeds demo users they need the generated password.

## Still open

| ID | Why | What is needed |
|---|---|---|
| F-29 rate units (docs said 2.5, engine reads fractions) | Reviewed `docs/guides/*` and `docs/reference/*`: every example uses fractions | Done; F-36 validation also rejects percent-looking rates |
| Licence text | Owner chose MIT | Done in `ca3cea2` |
| UI console data | The console keeps accounts, payments and transactions in browser state and only logs the API calls it would make (`logApiCall`); only login and a few reads reach the API | Decide whether the console should call the real API |

## Rejected
- F-30 (`.env.yaml` committed): not tracked by git.
- "EOD accrual is not idempotent": interest and penalty already have same-day guards; only statements duplicated (F-18, fixed).

## Found in the client audit (fixed)

| ID | Finding | Fix |
|---|---|---|
| F-35 | Both demo apps signed in as **ADMIN** with the password written in the public page. An ADMIN token works for every company on the deployment, so any visitor had full control. | Apps sign in as OPS (cannot cross companies, create funding, write off or register users). Funding pool seeded by migration 000009. The OPS demo password is still in the page, so the demo needs a deployment that holds only demo data. |
| F-36 | The BNPL app sent `interest_penalty_cap_percentage: '100'`. The engine reads fractions, so the OJK cap was 10,000% and never applied. | App sends `1.0`; product creation now rejects rates that look like percentages (interest above 5, penalty above 1, cap above 10 or missing when enabled) with 422. |
| F-37 | Each run of an app created another funding source. | Calls removed. |
| F-38 | A double click sent two payments with two different idempotency keys. | Identical in-flight mutating requests are shared in the apps. |
