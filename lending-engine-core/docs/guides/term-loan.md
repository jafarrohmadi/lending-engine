# Term Loan (Installment) Integration Guide

This guide explains how to integrate and use **Term Loans** (fixed installments) in `lending-engine-core`.

---

## 🏗️ 1. Concept

A Term Loan (or Installment-Based account) is a credit product where the customer receives a lump-sum disbursement at the start, and pays back in a predefined number of installments (e.g. 3, 6, 12 months).

Each installment represents a schedule specifying:
- Expected Principal, Interest, and Fees
- A fixed due date
- Overdue tracking (Days Past Due - DPD) and penalties

---

## 🛠️ 2. Step-by-Step Integration

### Step 2.1: Create a Term Loan Credit Product

To define a Term Loan product, make a `POST` request to `/api/v1/products` with the following parameters:

- `repayment_structure`: `"INSTALLMENT_BASED"`
- `interest_type`: `"DECLINING_BALANCE"` (or `"FLAT"`)
- `repayment_number_of_installments`: The number of months/tenor (e.g., `12`)
- `repayment_period_unit`: `"MONTHS"`
- `overpayment_handling`: `"ADVANCE_PAYMENT"` (usually, so excess pays future schedules)

### Step 2.2: Originate a Credit Account

Create a new credit account for a specific customer from the product template:

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: origination-key-123" \
  -d '{
    "credit_product_id": "product-uuid-222",
    "user_id": "customer-user-999",
    "currency_code": "IDR",
    "credit_limit": "5000.00"
  }'
```

The account will initially be in the `PENDING` state.

### Step 2.3: Disburse the Loan

To activate the account and generate the repayment schedule, trigger the disbursement:

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-333/disburse \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: disbursement-key-123"
```

This request:
1. Transitions the account state to `ACTIVE`.
2. Automatically calls `GenerateSchedules()` to split the `5000.00` principal into equal parts over the installments.
3. Inserts the `installment_schedules` records with state `PENDING`.
4. Creates a `DISBURSEMENT` transaction in the ledger.

---

## 💸 3. Repayment & Allocation

When the customer makes a payment:
- The payment is applied to the schedules in **FIFO** order (oldest due date first).
- Within each schedule, the repayment is distributed according to the product's allocation order (e.g. `PENALTY → FEE → INTEREST → PRINCIPAL`).

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-333/payments \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: payment-key-123" \
  -d '{
    "amount": "500.00",
    "currency_code": "IDR",
    "payment_method": "VA",
    "payment_channel": "BANK_TRANSFER",
    "external_reference": "TX-PAY-888"
  }'
```
If the payment is larger than the oldest installment's total due, the remaining amount cascades to the next installment. Any excess beyond the total account due is added to the `advance_payment_balance` to clear future installments.

---

## 🕛 4. End of Day & Late Detection

For Term Loans:
- If a customer does not fully repay an installment by its due date, the EOD process (`CalculateEODUsecase`) detects the overdue schedule.
- The schedule transitions to `LATE` and the account transitions to `IN_ARREARS`.
- Daily penalty calculations commence on the overdue principal based on the `penalty_rate`.
- If unpaid DPD (Days Past Due) exceeds the `default_dpd_threshold` (e.g., 90 days), the account state shifts to `DEFAULT` and further accruals are frozen.
- If it remains in `DEFAULT` for another 180 days, it is automatically written off.

---

## 📉 5. Partial Payment

If the customer makes a payment that is less than the total outstanding balance of the current due schedule:
1. The engine applies the partial payment according to the allocation order (e.g., clearing penalties, fees, and interest first, then applying the remainder to principal).
2. The remaining outstanding balance is tracked on the schedule.
3. The schedule's state remains `PENDING` (or `LATE` if past the due date) until the remaining balance is paid in full.

---

## 🔒 6. Account Closure

When all installment schedules of a Term Loan account are fully paid (principal, interest, fees, and penalties are all zero across all schedules):
1. The engine automatically triggers account closure.
2. The account state transitions to `CLOSED`.
3. An `ACCOUNT_CLOSED` outbox event is emitted, containing the final loan closure metadata.

---

## 🔗 7. See Also

- [Webhook Events Guide](./webhook-events.md) — Event catalog including `ACCOUNT_CLOSED` and `PAYMENT_COMPLETED`
- [Error Codes Reference](../reference/error-codes.md) — Error response formatting and validation rules
- [Sandbox & Testing Guide](./sandbox-testing.md) — Step-by-step Term Loan test scenario
- [Early Settlement & Restructure](./early-settlement.md) — How to pay off a term loan early or reamortize schedules
