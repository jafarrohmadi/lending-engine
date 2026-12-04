# Sandbox and Integration Testing Guide

This guide explains how to set up a local sandbox environment and step through end-to-end testing scenarios to validate your integration with `lending-engine-core`.

---

## 🏗️ 1. Environment Setup

To run a local sandbox, `lending-engine-core` provides a Docker Compose configuration containing the core engine with PostgreSQL and Redis.

### Docker Compose Configuration

Use the `docker-compose.yml` included in the project root to start all services:

```bash
docker-compose up -d
```

This starts:
- **PostgreSQL 16** on port `5432`
- **Redis 7** on port `6379`
- **lending-engine-core server** on port `8080`

### Health Check
Ensure the service is running and healthy by sending a request:

```bash
curl -X GET http://localhost:8080/health
```

---

## 🛠️ 2. Manual EOD Trigger

Time-sensitive calculations (such as interest accrual, late detection, and auto write-offs) normally run on a daily batch scheduler. During integration testing, you can trigger EOD calculations manually:

```bash
curl -X POST http://localhost:8080/api/v1/eod/calculate \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: manual-eod-trigger-01" \
  -H "Content-Type: application/json" \
  -d '{
    "target_date": "2026-06-29"
  }'
```

This updates the engine's internal date and runs all end-of-day processes for the specified `target_date`.

---

## 🔍 3. Outbox Inspection

`lending-engine-core` uses the Transactional Outbox Pattern to emit events asynchronously. To verify events during testing:

### Database Query
Inspect the database `outbox_events` table directly:

```sql
SELECT id, event_type, payload, status 
FROM outbox_events 
ORDER BY created_at DESC;
```

### Webhook Delivery Logs
If webhooks are registered, check delivery attempts and payloads:

```sql
SELECT webhook_id, event_id, status, response_status, attempt_count 
FROM webhook_delivery_logs 
ORDER BY created_at DESC;
```

---

## 📊 4. Scenario 1: Term Loan (Installment)

**Objective:** Test a standard term loan through origination, disbursement, three monthly repayments, and automatic closure.

### Step 4.1: Create Product
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: tl-prod-01" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "3-Month Installment Product",
    "repayment_structure": "INSTALLMENT_BASED",
    "currency_code": "IDR",
    "min_loan_amount": "100000.00",
    "max_loan_amount": "100000000.00",
    "min_tenor": 1,
    "max_tenor": 36,
    "interest_type": "DECLINING_BALANCE",
    "interest_rate": "0.02",
    "repayment_number_of_installments": 3,
    "repayment_period_unit": "MONTHS"
  }'
```
*(Returns `product-uuid-123`)*

### Step 4.2: Originate Account
```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: tl-acct-01" \
  -H "Content-Type: application/json" \
  -d '{
    "credit_product_id": "product-uuid-123",
    "user_id": "user-999",
    "currency_code": "IDR",
    "credit_limit": "3000000.00"
  }'
```
*(Returns `account-uuid-333`)*

### Step 4.3: Disburse Loan
```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-333/disburse \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: tl-disb-01"
```
*(Transitions account to `ACTIVE` and generates 3 schedules)*

### Step 4.4: Repay Month 1, 2, and 3
Run the following repayment commands sequentially:

```bash
# Month 1
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-333/payments \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: tl-pay-m1" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": "1040000.00",
    "currency_code": "IDR",
    "payment_method": "VA",
    "payment_channel": "BANK_TRANSFER"
  }'

# Month 2
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-333/payments \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: tl-pay-m2" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": "1020000.00",
    "currency_code": "IDR",
    "payment_method": "VA",
    "payment_channel": "BANK_TRANSFER"
  }'

# Month 3
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-333/payments \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: tl-pay-m3" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": "1010000.00",
    "currency_code": "IDR",
    "payment_method": "VA",
    "payment_channel": "BANK_TRANSFER"
  }'
```
*(After Month 3 payment, the account state automatically updates to `CLOSED` and emits `ACCOUNT_CLOSED`)*

---

## ⚡ 5. Scenario 2: BNPL (Bullet Repayment)

**Objective:** Test late-detection and penalty accrual for a BNPL account, followed by full payment and closure.

### Step 5.1: Create BNPL Product
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: bnpl-prod-01" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "30-Day Paylater",
    "repayment_structure": "BULLET_REPAYMENT",
    "currency_code": "IDR",
    "min_loan_amount": "5000.00",
    "max_loan_amount": "5000000.00",
    "min_tenor": 1,
    "max_tenor": 1,
    "interest_type": "FLAT",
    "interest_rate": "0.03",
    "penalty_rate": "0.002",
    "repayment_number_of_installments": 1,
    "repayment_period_unit": "DAYS"
  }'
```
*(Returns `product-bnpl`)*

### Step 5.2: Originate and Disburse
```bash
# Originate
curl -X POST http://localhost:8080/api/v1/credit-accounts \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: bnpl-acct-01" \
  -H "Content-Type: application/json" \
  -d '{
    "credit_product_id": "product-bnpl",
    "user_id": "user-888",
    "currency_code": "IDR",
    "credit_limit": "500000.00"
  }'

# Disburse
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-bnpl-111/disburse \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: bnpl-disb-01"
```

### Step 5.3: Simulate EOD Late Detection
To simulate the due date passing, trigger EOD calculation for a date 31 days in the future:

```bash
curl -X POST http://localhost:8080/api/v1/eod/calculate \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: bnpl-eod-late" \
  -H "Content-Type: application/json" \
  -d '{
    "target_date": "2026-07-30"
  }'
```
*(Account shifts to `IN_ARREARS`)*

### Step 5.4: Late Payment with Penalty
Pay off the full amount, which now includes the penalty accrued:

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-bnpl-111/payments \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: bnpl-pay-late" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": "516000.00",
    "currency_code": "IDR",
    "payment_method": "CASH",
    "payment_channel": "COUNTER"
  }'
```
*(Account is resolved and transitions to `CLOSED`)*

---

## 💳 6. Scenario 3: VCC (Statement-Based)

**Objective:** Verify VCC revolving card limit holds, settlements, statement generation, payment, and credit limit restoration.

### Step 6.1: Create VCC Product
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: vcc-prod-01" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Revolving Credit Card",
    "repayment_structure": "STATEMENT_BASED",
    "currency_code": "IDR",
    "min_loan_amount": "0.00",
    "max_loan_amount": "50000000.00",
    "min_tenor": 1,
    "max_tenor": 999,
    "interest_type": "DECLINING_BALANCE",
    "interest_rate": "0.025",
    "billing_cut_off_day": 25,
    "billing_due_day": 20,
    "minimum_payment_percentage": "0.10"
  }'
```
*(Returns `product-vcc`)*

### Step 6.2: Originate and Disburse
```bash
# Originate
curl -X POST http://localhost:8080/api/v1/credit-accounts \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: vcc-acct-01" \
  -H "Content-Type: application/json" \
  -d '{
    "credit_product_id": "product-vcc",
    "user_id": "user-777",
    "currency_code": "IDR",
    "credit_limit": "2000000.00"
  }'

# Disburse
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-vcc-111/disburse \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: vcc-disb-01"
```

### Step 6.3: Drawdown Authorization and Settlement
Reserve funds on card swipe, then settle the transaction:

```bash
# Authorize/Hold Limit
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-vcc-111/drawdowns/authorize \
  -H "X-Company-Id: company-uuid-111" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": "500000.00",
    "drawdown_type": "RETAIL_PURCHASE"
  }'

# Settle/Capture Funds
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-vcc-111/drawdowns/drawdown-uuid-hold-1/settle \
  -H "X-Company-Id: company-uuid-111" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": "500000.00"
  }'
```

### Step 6.4: Trigger Billing Statement Generation
Simulate reaching the billing cut-off day (e.g. 25th of the month):

```bash
curl -X POST http://localhost:8080/api/v1/eod/calculate \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: vcc-eod-statement" \
  -H "Content-Type: application/json" \
  -d '{
    "target_date": "2026-07-25"
  }'
```
*(Emits `STATEMENT_ISSUED` with the statement id and dates; read the amounts from `GET /api/v1/credit-accounts/{id}/statements`)*

### Step 6.5: Pay Billing Statement
Pay the full statement amount:

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-vcc-111/payments \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: vcc-pay-statement" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": "500000.00",
    "currency_code": "IDR",
    "payment_method": "BANK_TRANSFER",
    "payment_channel": "BANK_TRANSFER"
  }'
```
*(Revolves the credit limit back to its full amount: `2000000.00`)*

---

## 🔒 7. Scenario 4: Early Settlement

**Objective:** Verify calculation of early payoff quotes with interest waivers and immediate execution of early settlement.

### Step 7.1: Originate and Disburse
Create and disburse a term loan:

```bash
# Originate
curl -X POST http://localhost:8080/api/v1/credit-accounts \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: es-acct-01" \
  -H "Content-Type: application/json" \
  -d '{
    "credit_product_id": "product-uuid-123",
    "user_id": "user-666",
    "currency_code": "IDR",
    "credit_limit": "10000000.00"
  }'

# Disburse
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-es-111/disburse \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: es-disb-01"
```

### Step 7.2: Get Early Settlement Quote
Retrieve the payoff quote containing the outstanding principal and any waivers:

```bash
curl -X GET http://localhost:8080/api/v1/credit-accounts/account-es-111/early-settlement-quote \
  -H "X-Company-Id: company-uuid-111"
```
*(Expected response includes `outstanding_principal`, `remaining_interest_waiver`, and `total_settlement_amount`)*

### Step 7.3: Execute Early Settlement
Execute the early payoff using the exact quote amount:

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-es-111/early-settle \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: es-execute-01" \
  -H "Content-Type: application/json" \
  -d '{
    "settlement_amount": "10000000.00",
    "payment_method": "BANK_TRANSFER",
    "external_reference": "EARLY_SETTLE_TX_001"
  }'
```
*(Account state transitions to `CLOSED` and emits `ACCOUNT_CLOSED`)*

---

## 🔗 8. See Also

- [KPR / Mortgage Product Guide](./kpr-mortgage.md)
- [BNPL Guide](./bnpl.md)
- [VCC Guide](./vcc.md)
- [Term Loan Guide](./term-loan.md)
- [Early Settlement & Loan Restructure Guide](./early-settlement.md)
- [Webhook Events Guide](./webhook-events.md)
