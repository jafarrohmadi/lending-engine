# Virtual Credit Card (VCC) / Revolving Credit Integration Guide

This guide explains how to integrate and use **Virtual Credit Cards (VCC / Revolving Credit / Statement-Based)** products in `lending-engine-core`.

---

## 🏗️ 1. Concept

VCC (or Revolving Credit) is a credit structure where the customer has a revolving credit limit. Instead of pre-calculated fixed schedules, the customer can perform multiple transactional drawdowns (card swipes) over time.

Transactions accumulate during a monthly billing cycle. At the end of the billing cycle (cut-off date), a monthly **Billing Statement** is generated. The statement specifies:
- The total amount due (repayments and new drawdowns)
- A minimum payment due (e.g. 5% or 10% of the closing balance)
- A payment due date (usually 15-20 days after cut-off)

---

## 🛠️ 2. Step-by-Step Integration

### Step 2.1: Create a VCC Credit Product

To define a VCC product, make a `POST` request to `/api/v1/products` with:

- `repayment_structure`: `"STATEMENT_BASED"`
- `billing_cut_off_day`: Day of month when the statement is generated (e.g. `25` for the 25th of each month)
- `billing_due_day`: Number of days after cut-off that the payment is due (e.g. `20` days)
- `minimum_payment_percentage`: `0.10` (10% minimum payment due)
- `overpayment_handling`: `"ADVANCE_PAYMENT"` (excess stored in advance balance) or `"PRINCIPAL_REDUCTION"` (revolves and reduces outstanding principal directly)

### Step 2.2: Originate the Revolving Account

Create the account:

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: vcc-origination-1" \
  -d '{
    "credit_product_id": "product-uuid-vcc",
    "user_id": "customer-user-999",
    "currency_code": "IDR",
    "credit_limit": "2000.00"
  }'
```

### Step 2.3: Disburse the VCC Account

Trigger disbursement to activate the account. Note that for VCC, **no schedules are generated** at disbursement:

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-vcc/disburse \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: vcc-disbursement-1"
```

The account enters the `ACTIVE` state. Available credit is `2000.00`.

---

## 🛍️ 3. Drawdown & Limit Reservation

For revolving card swipe operations, a two-phase transaction execution is used:

### Step 3.1: Authorization (Hold Limit)
When the user swipes the card at a merchant, reserve the amount:

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-vcc/drawdowns/authorize \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -d '{
    "amount": "50.00",
    "drawdown_type": "RETAIL_PURCHASE"
  }'
```
This increases the account's `reserved_amount` by `50.00`. The available limit decreases to `1950.00`. No ledger transaction is posted yet.

### Step 3.2: Settlement (Capture Funds)
When the merchant settles the purchase (usually within 1-2 days):

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-vcc/drawdowns/drawdown-uuid-hold-1/settle \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -d '{
    "amount": "50.00"
  }'
```
This:
1. Reduces `reserved_amount` by `50.00`.
2. Increases `eod_balance_principal` by `50.00`.
3. Creates a `DISBURSEMENT` transaction (DEBIT) in the ledger.

---

## 🕛 4. Monthly Statement Generation (EOD)

During daily EOD processing, if the current calendar day matches the account's `billing_cut_off_day` (e.g. 25th):
1. `GenerateBillingStatement()` is called.
2. All `credit_transactions` logged since the last statement are summarized.
3. A `billing_statements` record is created:
   - `cut_off_date` = today
   - `due_date` = cut-off + `billing_due_day` (e.g. 15th of next month)
   - `total_amount_due` = total transactions and interest/fees
   - `minimum_payment_due` = `total_amount_due * minimum_payment_percentage`
   - `state` = `ISSUED`
4. An outbox event `STATEMENT_ISSUED` is dispatched.

---

## 💸 5. Statement Payment

When the customer pays their bill, the payment is recorded and distributed across statement charges in waterfall allocation order (Penalty -> Fee -> Interest -> Principal).

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-vcc/payments \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: vcc-payment-stmt-1" \
  -d '{
    "amount": "500.00",
    "currency_code": "IDR",
    "payment_method": "BANK_TRANSFER",
    "payment_channel": "BANK_TRANSFER",
    "external_reference": "TX-VCC-PAY-200"
  }'
```

If the payment satisfies `total_amount_due` in full, the statement state transitions to `PAID`.

---

## 🔄 6. Credit Limit Restoration

Unlike static installment loans, VCC accounts feature a revolving credit limit. As payments are recorded, the available credit limit is restored dynamically by the principal component of the payment: Available Limit (new) = Available Limit (current) + Payment Principal.

For example, if you have a `2000.00` limit with `50.00` principal outstanding, a payment of `50.00` principal restores the available credit limit back to `2000.00` immediately.

---

## 📉 7. Minimum Payment Flow

If the borrower pays at least the `minimum_payment_due` but less than the `total_amount_due`:
1. The statement transitions to the `PARTIALLY_PAID` state.
2. The account is considered in good standing (not marked `IN_ARREARS`).
3. The remaining outstanding principal continues to accrue daily interest at the product's configured rate until the next billing cut-off.

---

## 🔄 8. Drawdown Reversal (Merchant Refund)

If a customer returns a product or a transaction is disputed, the merchant issues a refund. To reverse a settled drawdown, trigger the reversal endpoint:

```bash
curl -X POST http://localhost:8080/api/v1/payments/payment-uuid-refund/reverse \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: vcc-refund-1"
```

This reversal:
1. Reduces the account's `eod_balance_principal` by the refunded amount.
2. Automatically restores the available credit limit by the refunded principal amount.
3. Creates a compensating ledger transaction to reconcile the credit balance.

---

## 🔔 9. STATEMENT_ISSUED Event

When a billing statement is cut, a `STATEMENT_ISSUED` event is written to the outbox. Downstream systems (such as notification services or email dispatchers) consume this payload to alert the customer.

**Event Payload Schema:**
```json
{
  "event_id": "event-uuid-abc",
  "event_type": "STATEMENT_ISSUED",
  "occurred_at": "2026-06-25T23:59:59Z",
  "company_id": "company-uuid-111",
  "payload": {
    "statement_id": "stmt-uuid-101",
    "account_id": "account-uuid-vcc",
    "statement_date": "2026-06-25T23:59:59Z",
    "due_date": "2026-07-10T23:59:59Z"
  }
}
```

The payload carries ids and dates only. Fetch amounts (total due, minimum payment) from `GET /api/v1/credit-accounts/{id}/statements`.

---

## 🔒 10. Account Closure

Because VCC is revolving in nature:
- When the outstanding balance reaches zero, the VCC account **remains open** and `ACTIVE` to accept future drawdowns.
- Unlike term loans, there is no automatic transition to `CLOSED` upon reaching a zero balance.
- Closure of a VCC account requires an explicit administrative action or account cancel request.

---

## 🔗 11. See Also

- [Webhook Events Guide](./webhook-events.md) — Webhook configurations and schema for `STATEMENT_ISSUED` events
- [Error Codes Reference](../reference/error-codes.md) — Standard HTTP and domain error mappings
- [Sandbox & Testing Guide](./sandbox-testing.md) — End-to-end sandbox testing scenarios for VCC revolving products

