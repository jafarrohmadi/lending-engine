# Buy Now Pay Later (BNPL) Integration Guide

This guide explains how to integrate and use **Buy Now Pay Later (BNPL / Bullet Repayment)** credit products in `lending-engine-core`.

---

## 🏗️ 1. Concept

BNPL (or Bullet Repayment) is a credit structure where the customer receives a disbursement for a purchase, and pays back the full outstanding amount (Principal + Interest + Fees) in a single maturity payment at the end of the term (e.g. after 30 days, 3 months, etc.).

Unlike Term Loans which have multiple installments, BNPL has exactly **one installment schedule** representing the full obligation.

---

## 🛠️ 2. Step-by-Step Integration

### Step 2.1: Create a BNPL Credit Product

To define a BNPL product, make a `POST` request to `/api/v1/products` with:

- `repayment_structure`: `"BULLET_REPAYMENT"`
- `repayment_number_of_installments`: `1` (This forces a single maturity date)
- `repayment_period_unit`: `"DAYS"` or `"MONTHS"` (e.g., unit `DAYS` with a tenor/installment period of `30`)
- `overpayment_handling`: `"PRINCIPAL_REDUCTION"` or `"ADVANCE_PAYMENT"`

### Step 2.2: Originate a Credit Account

Create a new credit account for a specific purchase from the BNPL product:

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: bnpl-origination-1" \
  -d '{
    "credit_product_id": "product-uuid-bnpl",
    "user_id": "customer-user-999",
    "currency_code": "IDR",
    "credit_limit": "150.00"
  }'
```

### Step 2.3: Disburse/Settle the Purchase

Trigger the disbursement to activate the account and generate the single schedule:

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-bnpl/disburse \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: bnpl-disbursement-1"
```

This request:
1. Transitions the account state to `ACTIVE`.
2. Generates a single `installment_schedules` row with `installment_number = 1`, `DueDate = now + 30 days`, and `expected_principal_amount = 150.00`.
3. Creates a `DISBURSEMENT` transaction in the ledger.

---

## 🕛 3. End of Day & Late Detection

For BNPL:
- If the customer does not repay on or before the due date, the EOD process (`CalculateEODUsecase`) detects the late schedule.
- The schedule transitions to `LATE` and the account transitions to `IN_ARREARS`.
- Daily penalty calculations commence based on the `penalty_rate` applied to the schedule's `due_principal_amount` (the unpaid principal of the single late obligation). For BNPL, `due_principal_amount` equals the total outstanding principal since there is only one schedule.
- If unpaid DPD exceeds the `default_dpd_threshold` (e.g. 30 days), the account state shifts to `DEFAULT` and further accruals are frozen.
- If it remains unpaid for another 180 days, it is automatically written off.

---

## 💸 4. Repayment & Allocation

When the borrower repays, the payment is applied using the standard FIFO waterfall allocation to the single schedule. To record a full settlement for a BNPL account, make the following `POST` request:

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-bnpl/payments \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: bnpl-payment-full-1" \
  -d '{
    "amount": "154500.00",
    "currency_code": "IDR",
    "payment_method": "VA",
    "payment_channel": "BANK_TRANSFER",
    "external_reference": "TX-BNPL-PAY-100"
  }'
```

The engine applies the funds to satisfy penalties, fees, interest, and finally the principal component. Once the schedule reaches a zero balance, its state transitions to `PAID`.

---

## 🔄 5. Payment Reversal

If a payment must be reversed due to a merchant dispute or chargeback, invoke the payment reversal endpoint:

```bash
curl -X POST http://localhost:8080/api/v1/payments/payment-uuid-100/reverse \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: bnpl-reversal-1"
```

Reversing a payment will:
1. Roll back the schedule state from `PAID` back to `PENDING` (or `LATE` if the due date has already passed).
2. Reinstate the outstanding balance in the ledger.
3. Post compensating ledger lines to balance the original payment transaction.

---

## 📉 6. Partial Payment

If the customer makes a payment that is less than the total outstanding balance:
1. The engine applies the partial payment to the single schedule according to the allocation order (e.g., clearing penalties, fees, and interest first, then applying the remainder to principal).
2. The remaining outstanding balance is tracked on the schedule.
3. The schedule's state remains `PENDING` (or `LATE` if past the due date) until the remaining balance is paid in full.

---

## 📊 7. Late Fee & Penalty Accrual

If a BNPL schedule is not fully satisfied by its due date, the engine initiates late tracking:
- **DPD Calculation:** Days Past Due (DPD) starts counting from the day after the due date: `DPD = current_date - due_date`.
- **Daily Penalty Accrual:** The engine accrues penalty charges daily based on the formula: `Daily Penalty = due_principal_amount × penalty_rate`, where `due_principal_amount` is the unpaid principal component of the single late schedule. For BNPL bullet repayment, `due_principal_amount` equals the full outstanding principal since there is only one maturity obligation.
- **State Transition to DEFAULT:** If the schedule's DPD exceeds `default_dpd_threshold` (e.g. 30 days), the account's state shifts to `DEFAULT`.

---

## 🔒 8. Account Closure

When the single installment schedule of a BNPL account is fully paid (principal, interest, fees, and penalties are all zero):
1. The engine automatically triggers account closure.
2. The account state transitions to `CLOSED`.
3. A `ACCOUNT_CLOSED` outbox event is emitted, containing the final loan closure metadata.

---

## 🔗 9. See Also

- [Webhook Events Guide](./webhook-events.md) — Event catalog including `ACCOUNT_CLOSED` and `PAYMENT_COMPLETED`
- [Error Codes Reference](../reference/error-codes.md) — Error response formatting and validation rules
- [Sandbox & Testing Guide](./sandbox-testing.md) — Step-by-step BNPL late fee and repayment test scenario

