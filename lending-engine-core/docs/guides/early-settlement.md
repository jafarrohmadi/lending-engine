# Early Settlement & Loan Restructure

Customers may need to settle their loans before the final maturity date — either to close the account entirely or to restructure the remaining obligations. This guide covers both early settlement and loan restructure flows.

---

## 1️⃣ Concept

**Early Settlement** allows a customer to fully repay an outstanding loan before the final scheduled due date. When early settlement is executed:

- Outstanding principal and all accrued interest/fees are paid in full.
- Remaining unaccrued interest (scheduled but not yet accrued) is waived.
- The account state transitions to `CLOSED` and is taken off the books.

Early settlement is permitted only on accounts in `ACTIVE` or `IN_ARREARS` state. Accounts in `PENDING`, `FROZEN`, `DEFAULT`, `WRITE_OFF`, or `CLOSED` state cannot be settled early.

**Loan Restructure** allows modification of an active loan's remaining schedule — for example, to extend the tenor, reduce the interest rate, or adjust the payment amounts through reamortization. The restructure generates a new amortization schedule replacing the remaining old schedules.

---

## 2️⃣ Settlement Quote

Before executing an early settlement, retrieve a settlement quote to show the customer the exact amount required to close the account.

### 2.1 Request

```bash
curl -X GET http://localhost:8080/api/v1/credit-accounts/account-uuid-333/early-settlement-quote \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "Authorization: Bearer your-api-key"
```

### 2.2 Response

```json
{
  "principal_outstanding": "4500.0000",
  "interest_outstanding": "250.0000",
  "fees_outstanding": "50.0000",
  "penalties_outstanding": "0.0000",
  "interest_waiver": "150.0000",
  "total_settlement_amount": "4800.0000"
}
```

### 2.3 Response Fields

| Field | Type | Description |
|---|---|---|
| `principal_outstanding` | Decimal string | Outstanding principal balance |
| `interest_outstanding` | Decimal string | Per installment: scheduled interest earned up to today (daily, over the installment's period) minus interest already paid on it |
| `fees_outstanding` | Decimal string | Unpaid fees |
| `penalties_outstanding` | Decimal string | Unpaid penalties |
| `interest_waiver` | Decimal string | Scheduled interest for days not yet passed; waived on settlement |
| `total_settlement_amount` | Decimal string | Principal + interest + fees + penalties. Does not include the waiver. `POST .../early-settle` must send exactly this amount (otherwise 422) |

The quote is valid for the day it is made: interest earned grows each day, so a quote from yesterday no longer matches.

---

## 3️⃣ Execute Settlement

Once the customer reviews the settlement quote and agrees to proceed, execute the early settlement via a POST request.

### 3.1 Request

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-333/early-settle \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: early-settle-key-123" \
  -H "Authorization: Bearer your-api-key" \
  -d '{
    "settlement_amount": "4800.00",
    "payment_method": "BANK_TRANSFER",
    "external_reference": "EARLY_SETTLE_TX_888"
  }'
```

### 3.2 Request Body

| Field | Type | Required | Description |
|---|---|---|---|
| `settlement_amount` | Decimal | Yes | The exact amount from the settlement quote; must match `total_settlement_amount` from quote response |
| `payment_method` | String | Yes | Payment channel (e.g., `BANK_TRANSFER`, `VA`, `CARD`) |
| `external_reference` | String | Yes | Idempotent reference from your payment system for auditability |

### 3.3 Response

```json
{
  "account_id": "account-uuid-333",
  "state": "CLOSED",
  "settled_at": "2025-01-15T10:35:00Z",
  "settlement_amount": "4800.00",
  "remaining_interest_waived": "150.00",
  "event_id": "evt_early_settle_789"
}
```

### 3.4 State Transition

When early settlement is successful:
- Account state transitions from `ACTIVE` or `IN_ARREARS` to `CLOSED`.
- All remaining schedules transition to `PAID` or are cancelled.
- The `ACCOUNT_CLOSED` event is emitted.
- The account is no longer available for drawdowns (terminal state).

### 3.5 Idempotency

The `X-Idempotency-Key` header is **required**. If the same idempotency key is retried:
- With **identical parameters** (same amount, reference, method): response is `200 OK` with the original settlement result.
- With **different parameters**: response is `409 Conflict` indicating the idempotency key was already used with different data.

---

## 4️⃣ Error Cases

### 4.1 Invalid Account State

If the account is not in `ACTIVE` or `IN_ARREARS` state, the settlement is rejected:

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-333/early-settle \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: early-settle-key-123" \
  -d '{"settlement_amount": "4800.00", ...}'
```

Response (422 Unprocessable Entity):

```json
{
  "error_code": "INVALID_ACCOUNT_STATE",
  "message": "Account state 'DEFAULT' does not permit early settlement. Allowed states: ACTIVE, IN_ARREARS",
  "request_id": "req-456",
  "account_state": "DEFAULT"
}
```

### 4.2 Mismatch Settlement Amount

If the provided amount does not match the quote:

```json
{
  "error_code": "SETTLEMENT_AMOUNT_MISMATCH",
  "message": "Settlement amount 4700.00 does not match quote 4800.00",
  "request_id": "req-457",
  "quoted_amount": "4800.00",
  "provided_amount": "4700.00"
}
```

---

## 5️⃣ Restructure

Loan restructuring allows modification of an active loan's remaining amortization schedule without closing the account. Common scenarios include:

- Extending the tenor (e.g., 12 months → 18 months) to reduce monthly payment.
- Reducing the interest rate due to improved creditworthiness.
- Adjusting the reamortization strategy (PROPORTIONAL vs. LAST_INSTALLMENT).

### 5.1 Request

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-333/restructure \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: restructure-key-124" \
  -H "Authorization: Bearer your-api-key" \
  -d '{
    "new_tenor": 18,
    "new_rate": "8.5",
    "reamortization_strategy": "LAST_INSTALLMENT"
  }'
```

### 5.2 Request Body

| Field | Type | Required | Description |
|---|---|---|---|
| `new_tenor` | Integer | Yes | New number of installments (e.g., 18 for 18 months); must be greater than the number of remaining installments |
| `new_rate` | Decimal | Yes | New interest rate (annual percentage); can be lower, same, or higher than current rate |
| `reamortization_strategy` | String | Yes | Reamortization approach: `PROPORTIONAL` (Note: `LAST_INSTALLMENT` is not currently implemented/supported by the calculation engine) |

### 5.3 Reamortization Strategies

| Strategy | Behavior |
|---|---|
| `PROPORTIONAL` | Allocates remaining principal across new installments proportionally, scaling existing payment amounts |
| `LAST_INSTALLMENT` | *(Planned / Not implemented by the calculation engine)* |

### 5.4 Response

```json
{
  "account_id": "account-uuid-333",
  "restructure_date": "2025-01-15T10:40:00Z",
  "old_tenor": 12,
  "new_tenor": 18,
  "old_rate": "9.0",
  "new_rate": "8.5",
  "reamortization_strategy": "LAST_INSTALLMENT",
  "new_schedules_count": 15,
  "new_monthly_payment": "285.50",
  "event_id": "evt_restructure_790"
}
```

### 5.5 State Transition

When restructure succeeds:
- All remaining old schedules transition to `RESTRUCTURED` state (historical record retained).
- New schedules are generated and inserted with state `PENDING`.
- The account remains in `ACTIVE` (or `IN_ARREARS` if currently overdue).
- The `ACCOUNT_RESTRUCTURED` event is emitted with the old and new schedule details.

### 5.6 Restructure Limit Validation

To manage credit risk and prevent perpetual loan rollover, the engine validates the account's restructure history against the product's configured limit.

#### Validation Rule
A restructure request is rejected if the account's existing restructure count has reached or exceeded the product's maximum allowed limit:
```
restructure_count >= max_restructure_count
```

#### Validation & Execution Sequence
The engine must perform validation and state mutations in a strict atomic order:
1. **Validate Limit**: Check `account.restructure_count >= product.max_restructure_count`. If the condition is met, immediately abort and reject the request.
2. **Execute Restructure**: Calculate the new terms, transition active unpaid schedules to `RESTRUCTURED`, and generate the new `PENDING` installment schedules.
3. **Increment Counter**: Increment `account.restructure_count++` only after the new terms and schedule generation are successfully computed.
4. **Persist & Commit**: Save the updated account details and new schedules, write outbox events, and commit the database transaction.

> [!IMPORTANT]
> **Transactional Atomicity**: `restructure_count` is incremented only after the restructure transaction has been successfully completed and is about to be committed. If the restructure transaction fails or is rolled back at any stage, `restructure_count` MUST NOT be incremented.

#### Concrete Boundary Scenarios
- **Scenario A (Limit Reached)**:
  - Configured `max_restructure_count` = `3`
  - Current `restructure_count` = `3`
  - Request: `POST /api/v1/credit-accounts/{id}/restructure`
  - Result: HTTP `422 Unprocessable Entity` with error code `MAX_RESTRUCTURE_EXCEEDED`. The restructure is blocked, and the transaction is aborted.
- **Scenario B (Under Limit)**:
  - Configured `max_restructure_count` = `3`
  - Current `restructure_count` = `2`
  - Request: `POST /api/v1/credit-accounts/{id}/restructure`
  - Result: **Success**. The account terms are modified, new schedules generated, and `restructure_count` is incremented to `3` upon successful transaction commit.

#### Example API Response on Failure
```json
{
  "success": false,
  "error": {
    "code": "MAX_RESTRUCTURE_EXCEEDED",
    "message": "account has reached the maximum allowed restructure count (current=3, limit=3)"
  }
}
```


---

## 6️⃣ Sequence Diagram

The early settlement workflow flows as follows:

```mermaid
sequenceDiagram
    participant Customer
    participant API
    participant Engine
    participant Events
 
    Customer->>API: GET .../early-settlement-quote
    API->>Engine: Retrieve account + schedules
    Engine-->>API: Quote response
    API-->>Customer: Settlement quote (outstanding principal, waived interest, total amount)
    
    Note over Customer: Customer reviews quote
    
    Customer->>API: POST .../early-settle
    API->>Engine: Validate account state (ACTIVE/IN_ARREARS)
    API->>Engine: Record settlement payment
    Engine->>Engine: Mark all schedules as PAID
    Engine->>Engine: Transition account to CLOSED
    Engine->>Events: Emit ACCOUNT_CLOSED + PAYMENT_COMPLETED
    Events-->>API: Event acknowledged
    API-->>Customer: Settlement confirmed, account CLOSED
```

---

## 7️⃣ See Also

- [KPR / Mortgage Guide](./kpr-mortgage.md) — Documentation of long-tenor INSTALLMENT_BASED products and their restructure use cases
- [Term Loan Guide](./term-loan.md) — Foundational guide to fixed installment repayment and FIFO payment allocation
- [State Machines](../architecture/state-machines.md) — Complete account state lifecycle and valid transitions
