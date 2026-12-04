# Bug-fix pass

Each item names the finding id used in `.kiro/specs/security-fixes/findings.md` and the evidence behind it.

## Money and balances
- **F-01** Principal was counted twice at the first EOD (a 3,000,000 loan showed 6,000,000 and interest was charged on that). The balance now moves when the event happens; EOD no longer re-adds disbursements and repayments from the transaction log.
- **F-02** Payment reversal changed nothing: repayment transactions were not linked to the payment, schedule or statement. They are now, and a reversal restores schedules, account totals and balance exactly (verified end to end).
- **F-33** Reversal posted one cash-versus-principal ledger entry for the whole payment, leaving portfolio, interest receivable and penalty income wrong. It now mirrors each allocation.
- **F-07** Statement-account overpayments were credited twice; installment-account overpayments left no transaction. Both are applied once and recorded.
- **F-06** The account update dropped `original_principal` and restructured terms. Fixed.
- **F-08, F-10** A revolving card no longer books its credit limit as lent principal on activation, and interest starts at disbursement.
- **F-11, F-15, F-19, F-13** Currency mismatch, early-settlement amount, restructure terms and manual transactions are validated.

## Cards
- **F-05, F-14** Drawdowns are stored. Settlement needs an open authorization of that account and an amount not above it, and works once. Over-limit authorization is 422, not 500.

## Security
- **F-03, F-09** Every read is scoped to the caller's company; another company's id is a 404. The journal endpoint uses the signed-in company.
- **F-04** Idempotency keys are enforced.
- **F-12, F-21, F-24 to F-26** Auth defaults to required; RBAC compares whole path segments; revocation is shared between instances; logout and refresh work for every role; the login limiter believes only trusted proxies; passwords need 8 characters.
- **F-20** Webhook URLs and connections are refused when they point at internal addresses.

## Events and batches
- **F-34** Webhooks were never delivered (shared outbox status, a row type missing `updated_at`, sender not deployed). The relay now claims rows atomically, backs off exponentially and gives up after 10 tries; webhook delivery runs in the HTTP server.
- **F-18** Statements on short months, no duplicate statement on an EOD rerun, and one failing account no longer stops EOD.

- **F-28** Product creation rejects an empty or YEARS `repayment_period_unit` with 422 (statement products may omit it). Those units made flat interest cover N days or N years while due dates moved monthly. Products already stored with such a unit are not changed.
- STATEMENT_ISSUED and ACCOUNT_DRAWDOWN_AUTHORIZED are now domain events written through the outbox mapper. Their payloads are unchanged.
- **F-39** Webhook retries: the 2^n-minute backoff overflowed after about 27 failures and then retried on every run. Now 1 minute doubling to 1 hour, at most 10 attempts, and rows left PROCESSING by a crashed sender are picked up after 15 minutes. Requests carry `X-Webhook-Event-Id`. The webhook guide's retry, body and signature sections now match what is sent (`X-Webhook-Signature`, hex HMAC of the body).
- **F-40** Migration 000010: the database refuses, at commit, a journal entry without lines or with debits different from credits, and lines that are not DEBIT/CREDIT or are negative.
- **F-41** The 000001 down migration now drops the journal tables, so a full rollback works.
## Owner decisions applied
- **F-17** The borrower pays the interest on the schedule. EOD no longer adds daily interest on top for DECLINING_BALANCE loans (they were charged about twice). EOD books the scheduled interest as it is earned (`INTEREST_ACCRUAL`), which also makes FLAT loans recognise interest income for the first time. Accounts accrued under the old rule are not re-billed.
- **F-16** Early-settlement quotes charge interest earned up to today; the rest of the scheduled interest is waived. A quote is valid for the day it is made.
- **F-22** Write-off clears principal, recognised unpaid interest, penalty and fee. New transaction types `WRITE_OFF_INTEREST`, `WRITE_OFF_PENALTY`, `WRITE_OFF_FEE`; schedules and statements become `WRITTEN_OFF`; `ACCOUNT_WRITTEN_OFF` gains `fee_written_off`.
- **F-12** Production refuses to start with `SEED_DEMO_USERS=true` and the default demo password. `init-prod-env.py` generates one; the demo apps need it.
- **F-23** Migration 000011: `credit_transactions.created_by` holds the signed-in user (NULL for EOD).
- Penalty and fee income stay cash basis (documented in `gl-mapping.md`). STATEMENT_ISSUED guides now show the 4 fields the engine sends.
## Exact money (F-27, spec `decimal-migration`)
- Money that is stored, allocated or journaled is computed with `pkg/util/decimal` (shopspring), rounded half-up to 4 decimals. IDR is displayed without decimals.
- Schedules now sum exactly to the principal; the last installment takes the rounding remainder. Before, FLAT 10,000,000 over 12 months summed to 9,999,999.9996 and a 240-month mortgage of 500,000,000 to 499,999,999.9994.
- Allocations across funding sources and components sum exactly; the remainder goes to the last part with a positive weight.
- Early-settlement amounts are compared exactly at 4 decimals.
- Drawdown request `amount` (and `settlement_amount`) should be a decimal string such as `"150000.5000"`. JSON numbers are still accepted for now and read from their text, not through float.
- The public what-if calculators keep float math for their analysis figures; their schedules come from the exact generator. A test (`TestFloatGuard`) fails on new float money code outside an allowlist.
- Fixed on the way: an "unlimited" OJK cap had a headroom of 999,999,999; a LAST_INSTALLMENT restructure applied the annual rate per period and gave every installment the same start date; funding percentages counted an updated source twice.

## Demo apps
- **F-43** The BNPL app read schedule fields that the API does not return, so the amount due was always 0, Pay sent the item price and the schedule table was blank. It now uses `state` and `due_*_amount` and pays the exact amount due, rounded up to whole rupiah. The VCC app sends drawdown amounts as strings.

## Later fixes in this pass
- **F-42** Statement minimum payment now uses the product's `minimum_payment_percentage`, copied to the account at origination (migration 000012). Existing accounts keep 10%; unset or 0 also means 10%. Product creation rejects values outside [0, 1]. The UI console sent `10` (1000%) and an OJK cap of `100`; it now sends `0.10` and `1.0`.
- **F-47** Overpayments reach the ledger: applied to principal, Dr cash / Cr portfolio; held as an advance, Dr cash / Cr the new liability code `gl_advance_payment_code` (products and accounts, migration 000013; empty means not posted). Reversals undo it.
- **F-48** The OJK cap now covers scheduled installment interest. At disbursement and restructure, interest is trimmed from the last installments so the schedule fits the cap; penalty accrual counts the whole scheduled interest. Existing schedules are unchanged.
- **F-44** Restructure `new_interest_rate` is passed through exactly and accepts the documented string form.
- **F-45** RBAC is an anchored policy table; a mutation without a policy line is ADMIN only.
- **F-46** The login rate limiter drops idle clients instead of keeping every IP until restart.
- **F-49** The demo apps no longer contain the OPS password; they ask for it and keep it only in memory.
- **F-50** The UI simulator computes rate products exactly (BigInt, half-up); percent-to-fraction conversion is exact.
- **F-51** With `PRINCIPAL_REDUCTION`, an overpayment larger than the principal still owed lost the excess (balance clamped to 0, while the journal credited it all to the portfolio). The excess is now held as an advance: new transaction type `OVERPAYMENT_ADVANCE`, Dr cash / Cr `gl_advance_payment_code`, undone on reversal.
- **F-52** EOD for a business day earlier than one already processed (a delayed or replayed queue message) is skipped; it used to set days past due back. Same-day reruns were already idempotent.
- **F-53** The EOD consumer rejects messages without `account_id` or `eod_date` and dead-letters failures to `eod.process.dlq` with an `x-failure-reason` header.
- Journal entries are validated in Go before they are written (balanced, sides, amounts, GL codes); the database check stays.
- New tests reconcile the ledger with account totals through full installment, bullet and card lifecycles, including reversals.
## Licence
The whole repository, including `lending-engine-core`, is MIT (owner decision 2026-12-04). The core README no longer mentions BUSL 1.1.
