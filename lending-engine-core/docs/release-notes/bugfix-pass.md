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
## Not changed (needs a decision, see findings)
F-16, F-17, F-22 (interest semantics, write-off amount) and the float arithmetic (F-27) are open.
