# KPR / Mortgage Integration Guide

This guide explains how to integrate and use **KPR (Kredit Pemilikan Rumah)** and general **mortgage products** in `lending-engine-core`. KPR is a long-tenor installment-based credit product with extended amortization periods (12–360 months), typically backed by real property collateral. It follows the `INSTALLMENT_BASED` repayment structure with declining balance interest calculation and optional reamortization.

---

## 🏗️ 1. Concept

A **KPR or mortgage** is a long-term credit product where the borrower receives a lump-sum principal disbursement (the loan amount) and repays it over an extended period (typically 10–30 years) in fixed or variable installments. Unlike short-tenor term loans, mortgages are characterized by:

- **Long tenor:** 12 to 360 months (1 to 30 years)
- **Larger principal:** Typically 100M–2B+, backed by real estate collateral
- **Declining balance interest:** Interest accrues only on the outstanding (unpaid) principal, not the original amount
- **Reamortization support:** Allows modification of tenor and/or rate mid-stream without fully closing the account
- **Collateral context:** Often includes property valuation, LTV (Loan-to-Value) ratio, and mortgage-specific underwriting

The account lifecycle mirrors a standard installment loan but spans longer and includes more sophisticated restructuring options.

### Differences from Term Loans

| Aspect | Term Loan | KPR / Mortgage |
| :--- | :--- | :--- |
| Typical Tenor | 3–12 months | 12–360 months |
| Interest Calculation | Declining balance (standard) | Declining balance (required for mortgages) |
| Principal Amount | Moderate (e.g., 5M–100M) | Large (e.g., 500M–5B+) |
| Collateral | Optional | Required (property); LTV tracking |
| Reamortization | Not typical | Common (rate/tenor adjustment) |
| Account Closure Trigger | Full principal + interest + fees repaid | Same, but often follows partial payment years |

---

## 🛠️ 2. Product Creation

To define a KPR product, make a `POST` request to `/api/v1/products` with the following parameters:

```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: kpr-product-001" \
  -d '{
    "name": "KPR 20 Tahun Standar",
    "currency_code": "IDR",
    "repayment_structure": "INSTALLMENT_BASED",
    "min_loan_amount": "100000000.00",
    "max_loan_amount": "5000000000.00",
    "min_tenor": 12,
    "max_tenor": 360,
    "repayment_number_of_installments": 240,
    "repayment_period_unit": "MONTHS",
    "interest_type": "DECLINING_BALANCE",
    "interest_rate": "0.055",
    "penalty_rate": "0.02",
    "processing_fee_value": "0.001",
    "processing_fee_type": "PERCENTAGE",
    "processing_fee_frequency": "ONE_TIME",
    "repayment_allocation_order": "PENALTY,FEE,INTEREST,PRINCIPAL",
    "overpayment_handling": "ADVANCE_PAYMENT",
    "enable_journal_entries": true,
    "reamortization_strategy": "PROPORTIONAL"
  }'
```

**KPR-specific required fields:**

| Field | Value / Notes |
| :--- | :--- |
| `repayment_structure` | Must be `"INSTALLMENT_BASED"` |
| `repayment_number_of_installments` | Tenor in months: valid range 12–360 |
| `repayment_period_unit` | Must be `"MONTHS"` for mortgages |
| `interest_type` | Must be `"DECLINING_BALANCE"` (not flat) |
| `interest_rate` | Annual rate as decimal (e.g., `0.055` for 5.5%) |
| `reamortization_strategy` | `"PROPORTIONAL"` (standard proportional) or `"LAST_INSTALLMENT"` *(Note: `LAST_INSTALLMENT` is not currently implemented/supported by the calculation engine)* |
| `overpayment_handling` | `"ADVANCE_PAYMENT"` (excess applies to future schedules) or `"PRINCIPAL_REDUCTION"` |

**Response:** The API returns a product UUID. Store this `product_id` for account origination.

---

## 👤 3. Account Origination

Create a new KPR credit account for a specific customer from the product template:

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: kpr-origination-customer-99" \
  -d '{
    "credit_product_id": "product-uuid-kpr-20yr",
    "user_id": "customer-user-99",
    "currency_code": "IDR",
    "credit_limit": "800000000.00"
  }'
```

**Request body fields:**

| Field | Type | Required | Description |
| :--- | :--- | :--- | :--- |
| `credit_product_id` | string (UUID) | Yes | The KPR product template UUID from Step 2 |
| `user_id` | string | Yes | Customer identifier in your system |
| `currency_code` | string | Yes | ISO 4217 currency code (3 chars, e.g., `"IDR"`) |
| `credit_limit` | string (decimal) | Yes | Loan amount / credit limit in base currency (e.g., 800M IDR) |

**Response:** The API returns an account object with `account_id` and initial state `PENDING`. The account is not yet active.

---

## 💸 4. Disbursement

To activate the KPR account and trigger automatic schedule generation, invoke the disbursement endpoint:

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-kpr-999/disburse \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: kpr-disburse-001"
```

**What happens on disbursement:**

1. Account state transitions to `ACTIVE`
2. `GenerateSchedules()` automatically splits the principal into equal (or proportional, per config) installments across the tenor
3. Each installment schedule is created with state `PENDING` and includes:
   - Due date (calculated from origination date + installment month)
   - Expected principal component (primary balance)
   - Expected interest component (accrued on remaining balance)
   - Expected fees (if configured)
4. A `DISBURSEMENT` transaction is posted to the ledger, crediting the customer's principal balance and debiting a loan receivable account
5. An `ACCOUNT_ACTIVATED` outbox event is emitted

**Schedule Generation Example:**

For a KPR product with:
- Principal: 800M
- Tenor: 240 months
- Rate: 5.5% annual
- Interest: declining balance

The engine calculates:
- Monthly installment: ~5.69M (fixed, calculated via annuity formula)
- Schedule #1 (Month 1): Principal 2.34M, Interest 3.67M, Due date = Day 0 + 1 month
- Schedule #2 (Month 2): Principal 2.35M, Interest 3.65M, Due date = Day 0 + 2 months
- ... (continuing through month 240 with declining interest, increasing principal per schedule)

---

## 📋 5. Schedule Inspection

To inspect the generated repayment schedule, query the schedule endpoint:

```bash
curl -X GET http://localhost:8080/api/v1/credit-accounts/account-uuid-kpr-999/schedule \
  -H "X-Company-Id: company-uuid-111"
```

**Query parameters (optional):**

| Param | Type | Description |
| :--- | :--- | :--- |
| `state` | string | Filter by schedule state: `PENDING`, `PAID`, `LATE`, `RESTRUCTURED` |
| `from_due_date` | date (YYYY-MM-DD) | Include schedules due on or after this date |
| `to_due_date` | date (YYYY-MM-DD) | Include schedules due on or before this date |
| `limit` | integer | Pagination limit (default 50) |
| `offset` | integer | Pagination offset (default 0) |

**Response:** A paginated array of schedule objects.

**Example response (first 2 schedules of 240):**

```json
{
  "data": [
    {
      "schedule_id": "sched-1",
      "account_id": "account-uuid-kpr-999",
      "installment_number": 1,
      "due_date": "2024-02-15",
      "principal_due": "2340000.00",
      "interest_due": "3670000.00",
      "fee_due": "0.00",
      "penalty_due": "0.00",
      "total_due": "6010000.00",
      "state": "PENDING",
      "days_past_due": 0
    },
    {
      "schedule_id": "sched-2",
      "account_id": "account-uuid-kpr-999",
      "installment_number": 2,
      "due_date": "2024-03-15",
      "principal_due": "2350000.00",
      "interest_due": "3665000.00",
      "fee_due": "0.00",
      "penalty_due": "0.00",
      "total_due": "6015000.00",
      "state": "PENDING",
      "days_past_due": 0
    }
  ],
  "total": 240,
  "limit": 50,
  "offset": 0
}
```

---

## 💳 6. Repayment

When the customer makes a KPR payment, the engine applies the payment to schedules in **FIFO order** (oldest due date first) using the configured **waterfall allocation** (`PENALTY → FEE → INTEREST → PRINCIPAL`).

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-kpr-999/payments \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: kpr-payment-month-1" \
  -d '{
    "amount": "6010000.00",
    "currency_code": "IDR",
    "payment_method": "BANK_TRANSFER",
    "payment_channel": "BANK_TRANSFER",
    "external_reference": "TX-KPR-202401-001"
  }'
```

**Request body fields:**

| Field | Type | Required | Description |
| :--- | :--- | :--- | :--- |
| `amount` | string (decimal) | Yes | Payment amount in account currency |
| `payment_method` | string | Yes | Channel: `"BANK_TRANSFER"`, `"VA"`, `"CASH"`, etc. |
| `external_reference` | string | No | Your system's transaction ID for reconciliation |

**Payment Allocation Logic:**

1. The payment is applied to the **oldest PENDING schedule** first
2. Within that schedule, the allocation order is applied: `PENALTY → FEE → INTEREST → PRINCIPAL`
3. If the payment fully satisfies the oldest schedule, the schedule state transitions to `PAID`
4. Any remaining payment amount cascades to the next oldest unpaid schedule
5. If payment exceeds all outstanding schedules, the excess is stored in `advance_payment_balance` to pre-pay future schedules

**Example:**

- Schedule #1 due: Principal 2.34M, Interest 3.67M, Total 6.01M (all components pending payment)
- Customer pays: 6.5M
- Allocation:
  - Penalty on Sched #1: 0 (none owed)
  - Fee on Sched #1: 0 (none owed)
  - Interest on Sched #1: 3.67M paid (fully covered)
  - Principal on Sched #1: 2.34M paid (fully covered)
  - Sched #1 state → `PAID`
  - Remaining payment: 6.5M − 6.01M = 0.49M → applies to Schedule #2
  - Schedule #2 interest receives 0.49M payment; remaining interest of 3.165M is still pending

---

## 🕛 7. EOD & Late Detection

During daily **End-of-Day (EOD)** processing, the engine:

1. **Accrues interest** on all active accounts: each schedule's accrued interest is incremented by `(eod_balance_principal × daily_rate)` — interest uses the total outstanding loan balance.
2. **Detects late schedules**: if a schedule's due date has passed and its total amount due remains unpaid, **Days Past Due (DPD)** is calculated as `today − due_date`
3. **Applies penalties**: if `DPD > 0`, the daily penalty is accrued per late schedule: `(due_principal_amount × penalty_rate)` — penalty uses only the **unpaid principal of the late obligation**, never the total outstanding loan balance. See [Penalty Accrual — ADR](../architecture/business-rules.md#33-penalty-accrual) for the rationale.
4. **State transitions:**
   - When DPD ≥ 1 day: schedule state → `LATE`
   - When DPD ≥ 30 days (or configurable threshold): account state → `IN_ARREARS`
   - When DPD ≥ 90+ days (or configurable threshold): account state → `DEFAULT`
   - When account remains in `DEFAULT` ≥ 180 days: auto write-off → account state → `WRITE_OFF`

**Example late detection:**

- Schedule #1 due date: 2024-02-15, Principal due: 2,340,000 IDR (this installment's principal component only)
- Today: 2024-03-20 (DPD = 34 days)
- Penalty accrual per day: **2,340,000 × 2% / 365 ≈ 128 IDR** ← engine uses `due_principal_amount` of Schedule #1
- Cumulative penalty over 34 days: ≈ **4,360 IDR**

> [!NOTE]
> If the engine were incorrectly using `outstanding_principal` (800,000,000 IDR) as the base:
> `800,000,000 × 2% / 365 = 43,835 IDR/day` — over **343× higher** — making the penalty commercially unreasonable for a borrower who missed a single monthly installment. The engine correctly limits the penalty base to the overdue obligation only.
- Schedule #1 state → `LATE`; account state → `IN_ARREARS`
- An `ACCOUNT_IN_ARREARS` outbox event is emitted

### Arrears Tolerance

Some configurations support an **arrears tolerance window** (e.g., 15 days) before triggering the account-level `IN_ARREARS` state. This allows minor delays without affecting credit status. Consult your product configuration for tolerance thresholds.

---

## 🔒 8. Account Closure

### Automatic Closure on Full Repayment

When the final schedule is fully paid (all principal, interest, fees, and penalties satisfied), the account state automatically transitions to **`CLOSED`**. This occurs without explicit user action.

**Conditions for automatic closure:**

1. All `PENDING` schedules have been paid to zero balance
2. All `LATE` schedules have been caught up and paid
3. No outstanding principal, interest, fees, or penalties remain
4. Account had reached `ACTIVE` state (not stuck in `PENDING` or pre-disbursement)

**On closure:**

1. Account state → `CLOSED`
2. An `ACCOUNT_CLOSED` outbox event is emitted with the closure metadata:
   - `account_id`, `company_id`, `closed_at` timestamp
   - Total amount paid, total interest accrued, total fees charged, total penalties assessed
3. The account is read-only going forward; no new payments can be recorded

### Manual Closure via Early Settlement

A KPR can be closed early (before the final scheduled due date) via the **early settlement** flow. See [Early Settlement & Loan Restructure Guide](./early-settlement.md) for details on:
- Retrieving a payoff quote with interest waiver
- Executing early settlement
- Restructuring the remaining schedule (adjusting tenor and/or rate)

---

## 📊 9. Full Lifecycle Example

This example shows a 6-month KPR (for brevity) through full closure:

1. **Create product:**
   ```bash
   POST /api/v1/products
   # tenor: 6 months, rate: 5.5% annual, declining balance
   ```

2. **Originate account:**
   ```bash
   POST /api/v1/credit-accounts
   # principal: 12M, product_id: product-kpr
   ```

3. **Disburse:**
   ```bash
   POST /api/v1/credit-accounts/{id}/disburse
   # Generates 6 monthly schedules, account → ACTIVE
   ```

4. **First payment (Month 1):**
   ```bash
   POST /api/v1/credit-accounts/{id}/payments
   # amount: 2.05M (principal) + interest + fees
   # Schedule #1 → PAID
   ```

5. **Subsequent payments (Months 2–5):**
   ```bash
   POST /api/v1/credit-accounts/{id}/payments
   # Similar payments for each of Schedules #2–#5
   ```

6. **Final payment (Month 6):**
   ```bash
   POST /api/v1/credit-accounts/{id}/payments
   # Amount covers final principal + interest + any residual fees
   # Schedule #6 → PAID
   # Account state → CLOSED
   # ACCOUNT_CLOSED event emitted
   ```

---

## 🔗 10. See Also

- [Term Loan Integration Guide](./term-loan.md) — standard installment-based credit product with shorter tenor
- [Early Settlement & Loan Restructure Guide](./early-settlement.md) — payoff quotes, early settlement, and reamortization
- [Product Configuration Reference](../reference/product-configuration.md) — complete field reference for `POST /api/v1/products`
- [Error Codes Reference](../reference/error-codes.md) — standard error responses and troubleshooting
- [Webhook Events Guide](./webhook-events.md) — event types and payloads for integrations (e.g., `ACCOUNT_ACTIVATED`, `ACCOUNT_CLOSED`)
- [Sandbox & Testing Guide](./sandbox-testing.md) — end-to-end test scenarios for KPR and other products
