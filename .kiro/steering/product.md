# Product

crediq.id is a lending-as-a-service monorepo: a reusable core lending engine plus a UI console and two demo apps.

- Products supported: Term Loan (INSTALLMENT), BNPL (BULLET), KPR/Mortgage, revolving Virtual Credit Card (STATEMENT_BASED).
- The engine is a pure financial engine. It handles schedules, repayment allocation, double-entry ledger, penalty accrual and credit lifecycle.
- Out of scope: KYC, credit scoring, moving real money, regulatory compliance, consumer UI in core.
- Multi-tenant by `company_id`. Roles: ADMIN, OPS, RISK, AUDITOR.

## Business invariants (never break)
- Money is `DECIMAL(20,4)` in Postgres. In Go, amounts are strings on aggregates and entities, and arithmetic is exact decimal via `pkg/util/decimal` (shopspring, half-up at 4 decimals). Float is only allowed in the allowlisted public calculators and DBR solvers (`guard/allowlist.txt`, enforced by `TestFloatGuard`). Do not add new float math without asking.
- The principal balance (`eod_balance_principal`) changes at the moment of each event (disburse, drawdown settle, repayment, reversal, overpayment). EOD does not recompute it from transactions.
- Ledger is immutable double-entry: sum of debits equals sum of credits per journal. Corrections use reversal entries. No updates, deletes or soft deletes on financial data.
- Repayment waterfall is FIFO across oldest unpaid schedules, default order PENALTY, FEE, INTEREST, PRINCIPAL.
- OJK 100% cap: accumulated interest and penalties never exceed 100% of principal. Enforced in EOD accruals and, for installment loans, when schedules are generated (disbursement, restructure: interest trimmed from the last installments; penalty headroom counts all scheduled interest).
- Mutating endpoints honor `X-Idempotency-Key`.
- Balance mutations lock the credit account row (`SELECT ... FOR UPDATE`).
- Every query and mutation is scoped by `company_id`.

## Account lifecycle
PENDING, ACTIVE, OVERDUE, DEFAULT, CLOSED, plus FROZEN and WRITTEN_OFF. See `lending-engine-core/docs/architecture/state-machines.md`.

## Apps
- `apps/bnpl-checkout` (KiraPay): consumer BNPL, BULLET 30-day and INSTALLMENT 3x/6x.
- `apps/vcc-corporate` (VaultCard): B2B revolving VCC, two-phase authorize and settle, freeze/unfreeze.
- `lending-engine-ui`: ops console and GL inspector.
