# Webhook Events Reference Guide

This guide documents all webhook events emitted by `lending-engine-core`. Webhooks enable event-driven integrations, allowing your systems to react in real-time to account state changes, payments, and other key events.

---

## 🏗️ 1. Concept

`lending-engine-core` uses the **Transactional Outbox Pattern** to ensure reliable event delivery. When a mutation occurs (e.g., account activation, payment recording), an `outbox_event` record is atomically persisted in the database. A background worker reads from the outbox and delivers events to registered webhook endpoints via HTTP POST.

This pattern guarantees:
- **At-least-once delivery**: Events are retried until explicitly acknowledged or exhausted.
- **Ordered delivery per account**: Events for a single account are delivered in sequence.
- **No data loss**: Events are durable in the database before delivery is attempted.

---

## 📝 2. Webhook Registration

To receive events, register a webhook endpoint using `POST /api/v1/webhooks`:

```bash
curl -X POST http://localhost:8080/api/v1/webhooks \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -d '{
    "url": "https://your-domain.com/webhooks/crediq",
    "event_types": [
      "ACCOUNT_ACTIVATED",
      "PAYMENT_COMPLETED",
      "STATEMENT_ISSUED"
    ],
    "secret": "your-webhook-secret-key-min-32-chars-long"
  }'
```

**Required Fields:**

- `url` (string): HTTPS endpoint where events will be delivered. Must respond with HTTP 2xx within 30 seconds.
- `event_types` (array of strings): List of event types to subscribe to. Omit or leave empty to subscribe to all events.
- `secret` (string): Minimum 32 characters. Used to generate the signature header for authenticity verification.

**Response:**

```json
{
  "webhook_id": "webhook-uuid-123",
  "company_id": "company-uuid-111",
  "url": "https://your-domain.com/webhooks/crediq",
  "event_types": ["ACCOUNT_ACTIVATED", "PAYMENT_COMPLETED", "STATEMENT_ISSUED"],
  "active": true,
  "created_at": "2025-01-15T10:30:00Z"
}
```

---

## 📦 3. Delivery Envelope

> **Current behaviour.** The sender posts the event payload itself as the request body (the `payload` object below, not the envelope). Event metadata travels in headers:
>
> | Header | Content |
> |---|---|
> | `X-Webhook-Event` | Event type, e.g. `PAYMENT_COMPLETED` |
> | `X-Webhook-Event-Id` | Outbox event id. Stable across retries; use it to drop repeats |
> | `X-Webhook-Signature` | Hex HMAC-SHA256 of the raw body with the endpoint secret |
>
> The envelope below is the event schema used in `docs/reference/event-schemas/`; it is not what the HTTP body contains today.

The event schema wraps the event data with metadata:

```json
{
  "event_type": "ACCOUNT_ACTIVATED",
  "event_id": "evt-uuid-abc123",
  "occurred_at": "2025-01-15T10:30:00Z",
  "company_id": "company-uuid-111",
  "payload": {
    "account_id": "account-uuid-456",
    "product_id": "product-uuid-789",
    "credit_limit": "5000.00",
    "currency": "IDR",
    "state": "ACTIVE"
  }
}
```

**Envelope Fields:**

| Field | Type | Description |
|---|---|---|
| `event_type` | string | Categorical event identifier (e.g., `ACCOUNT_ACTIVATED`) |
| `event_id` | string | Unique identifier for this event; used for idempotent processing on the receiver side |
| `occurred_at` | ISO 8601 timestamp | Server time when the event was generated |
| `company_id` | UUID string | Tenant identifier; enables routing to correct client in multi-tenant systems |
| `payload` | object | Event-specific data; structure varies by event_type |

---

## 🔄 4. Retry Policy

When a webhook delivery fails (HTTP status outside 2xx range or timeout), `lending-engine-core` retries with exponential backoff:

**Retry Configuration:**

- **Max Attempts**: 10 failed attempts, then delivery stops
- **Initial Delay**: 1 minute
- **Backoff Multiplier**: 2x (exponential)
- **Max Delay**: 1 hour
- **Timeout per Request**: 10 seconds
- **Polling**: the sender checks for due events every 10 seconds, so a retry can start up to 10 seconds after its time

**Retry Sequence:**
1. Attempt 1: when the event is created
2. Attempt 2: +1 minute
3. Attempt 3: +2 minutes
4. Attempt 4: +4 minutes
5. ... (doubling: 8, 16, 32 minutes, then 1 hour)
6. Attempt 10: last attempt; no retry after it fails

An event counts as delivered when at least one of the company's endpoints accepts it. A failure retries every endpoint of the company, so an endpoint that already accepted the event can receive it again; use `X-Webhook-Event-Id` to drop the repeat.

**After the last attempt:**

The event stays in `outbox_events` with status `FAILED` and `retry_count = 10`, and is not sent again. Each attempt is recorded in `webhook_delivery_logs` (HTTP status, response body, error). To resend, set the row back to `PENDING` with `retry_count = 0`.

If the sender stops while delivering (crash or restart), the event is picked up again after 15 minutes. This can deliver it twice.

**Acknowledgment:**

A successful delivery is confirmed when the receiving endpoint returns HTTP status `200–299`. Any other status code (3xx, 4xx, 5xx) or network timeout triggers a retry.

---

## 🔐 5. Signature Validation

Every webhook request includes an `X-Webhook-Signature` header containing an HMAC-SHA256 signature of the raw body. Use it to verify that the request came from the engine and was not changed.

**Signature Generation (server-side, for reference):**

```
payload_body = raw HTTP body (before JSON parsing)
signature    = hex(HMAC-SHA256(endpoint_secret, payload_body))
Header: X-Webhook-Signature: {signature}     (lowercase hex, no prefix)
```

The signature covers the body only; there is no timestamp. To reject replays, store each `X-Webhook-Event-Id` you have processed and ignore repeats.

**Verification Example (Node.js):**

```javascript
const crypto = require('crypto');

function verifyWebhookSignature(req, secret) {
  const signature = req.headers['x-webhook-signature'];
  const body = req.rawBody; // raw unparsed body (Buffer)

  if (!signature || !body) {
    return false;
  }

  const expected = crypto
    .createHmac('sha256', secret)
    .update(body)
    .digest('hex');

  // Constant-time comparison; lengths must match first
  const a = Buffer.from(signature);
  const b = Buffer.from(expected);
  return a.length === b.length && crypto.timingSafeEqual(a, b);
}

// Usage in Express middleware
app.post('/webhooks/crediq', (req, res) => {
  if (!verifyWebhookSignature(req, 'your-webhook-secret-key')) {
    return res.status(401).json({ error: 'Unauthorized' });
  }

  const event = req.body;
  // Process event
  res.status(200).json({ received: true });
});
```

**Verification Example (Python):**

```python
import hmac
import hashlib
def verify_webhook_signature(headers, body, secret):
    signature = headers.get('X-Webhook-Signature', '')

    if not signature:
        return False

    raw = body if isinstance(body, bytes) else body.encode()
    expected = hmac.new(secret.encode(), raw, hashlib.sha256).hexdigest()

    # Constant-time comparison
    return hmac.compare_digest(signature, expected)

# Usage in Flask
from flask import Flask, request

@app.route('/webhooks/crediq', methods=['POST'])
def webhook_handler():
    if not verify_webhook_signature(request.headers, request.data, 'your-webhook-secret-key'):
        return {'error': 'Unauthorized'}, 401

    event = request.json
    # Process event
    return {'received': True}, 200
```

---

## 📋 6. Event Catalog

This section documents all 9 event types emitted by `lending-engine-core`, matching the `OutboxEventType` constants defined in the engine.

### ACCOUNT_ACTIVATED

**Trigger:** An account transitions to `ACTIVE` state after disbursement is successfully recorded.

**Payload Schema:**

```json
{
  "account_id": "uuid",
  "company_id": "uuid",
  "credit_product_id": "uuid",
  "user_id": "uuid",
  "state": "ACTIVE",
  "credit_limit": "5000.00",
  "currency": "IDR",
  "repayment_structure": "INSTALLMENT_BASED",
  "activated_at": "2025-01-15T10:30:00Z"
}
```

---

### PAYMENT_COMPLETED

**Trigger:** A payment is successfully recorded and posted to the account. The transaction is committed and ledger entries are created.

**Payload Schema:**

```json
{
  "account_id": "uuid",
  "company_id": "uuid",
  "payment_id": "uuid",
  "amount": "500.00",
  "currency": "IDR",
  "payment_method": "VA",
  "external_reference": "TX-PAY-12345",
  "principal_applied": "450.00",
  "interest_applied": "40.00",
  "penalty_applied": "10.00",
  "fee_applied": "0.00",
  "processed_at": "2025-01-15T11:45:00Z",
  "account_state_after": "ACTIVE"
}
```

---

### ACCOUNT_CLOSED

**Trigger:** An account reaches zero outstanding balance and is eligible for closure. This occurs after the final payment is recorded and processed, or immediately after early settlement, or after write-off. The account transitions to `CLOSED` state.

**Payload Schema:**

```json
{
  "account_id": "uuid",
  "company_id": "uuid",
  "state": "CLOSED",
  "closure_reason": "FULL_SETTLEMENT",
  "closed_at": "2025-03-15T14:30:00Z",
  "total_principal_repaid": "5000.00",
  "total_interest_paid": "500.00",
  "total_penalty_paid": "0.00",
  "total_fees_paid": "50.00"
}
```

**Closure Reason Values:**
- `FULL_SETTLEMENT`: All obligations paid in full
- `EARLY_SETTLEMENT`: Early payoff completed
- `WRITTEN_OFF`: Account written off after prolonged default

---

### STATEMENT_ISSUED

**Trigger:** For `STATEMENT_BASED` (VCC / revolving) accounts, a monthly billing statement is generated at the EOD process if the current date matches the account's `billing_cut_off_day`. The statement captures all transactions for the billing period and is marked `ISSUED`.

**Payload Schema:**

```json
{
  "statement_id": "01J7Z5X4Y3Z2W1V0U9T8S7R6QC",
  "account_id": "uuid",
  "statement_date": "2025-01-25T00:05:00+07:00",
  "due_date": "2025-02-09T00:05:00+07:00"
}
```

Amounts (totals, minimum payment) are not in the event. Read them with `GET /api/v1/credit-accounts/{account_id}/statements`. The schema is `docs/reference/event-schemas/statement_issued.schema.json`.

---

### ACCOUNT_DEFAULT

**Trigger:** EOD processing detects that Days Past Due exceeds the product's `default_dpd_threshold` (e.g., 90 days). The account transitions to `DEFAULT` state.

**Payload Schema:**

```json
{
  "account_id": "uuid",
  "company_id": "uuid",
  "state": "DEFAULT",
  "days_past_due": 95,
  "default_dpd_threshold": 90,
  "outstanding_principal": "1500.00",
  "outstanding_interest": "150.00",
  "outstanding_penalty": "50.00",
  "defaulted_at": "2025-02-25T00:15:00Z"
}
```

---

### ACCOUNT_WRITTEN_OFF

**Trigger:** An account in `DEFAULT` state has remained unresolved for more than 180 days. The system automatically transitions the account to `WRITE_OFF`, and all remaining outstanding balance is written off (removed from receivables). This can also be triggered manually by an administrator.

Amounts: `principal_written_off` is the outstanding principal balance; `interest_written_off` is interest the ledger recognised and was not paid (scheduled interest not yet earned is cleared without being counted); `penalty_written_off` and `fee_written_off` are the unpaid penalty and fee. After the event, every due amount on the account is 0.

**Payload Schema:**

```json
{
  "account_id": "uuid",
  "company_id": "uuid",
  "state": "WRITE_OFF",
  "days_past_due": 185,
  "principal_written_off": "1500.00",
  "interest_written_off": "180.00",
  "penalty_written_off": "60.00",
  "fee_written_off": "0.00",
  "written_off_at": "2025-08-10T00:15:00Z"
}
```

---

### ACCOUNT_IN_ARREARS

**Trigger:** EOD processing `LateDetection()` detects that a schedule or statement is overdue (past its due date and not fully paid). The account transitions from `ACTIVE` to `IN_ARREARS` state.

**Payload Schema:**

```json
{
  "account_id": "uuid",
  "company_id": "uuid",
  "state": "IN_ARREARS",
  "days_past_due": 5,
  "first_overdue_date": "2025-01-20",
  "total_overdue_amount": "750.00",
  "occurred_at": "2025-01-25T00:15:00Z"
}
```

---

### ACCOUNT_RESTRUCTURED

**Trigger:** A loan restructure operation is successfully completed. The existing schedule is replaced with a new amortization schedule based on revised terms (tenor, rate, or both).

**Payload Schema:**

```json
{
  "account_id": "uuid",
  "company_id": "uuid",
  "old_tenor": 12,
  "new_tenor": 18,
  "old_rate": "12.00",
  "new_rate": "10.50",
  "reamortization_strategy": "PROPORTIONAL",
  "old_schedules_count": 12,
  "new_schedules_count": 18,
  "restructured_at": "2025-02-10T14:00:00Z"
}
```

---

### PAYMENT_REVERSED

**Trigger:** A previously recorded payment is reversed (refunded). The reversal transaction is committed, ledger entries are reversed, and the account balance is restored.

**Payload Schema:**

```json
{
  "account_id": "uuid",
  "company_id": "uuid",
  "original_payment_id": "uuid",
  "reversal_payment_id": "uuid",
  "reversal_reference": "REFUND-REF-67890",
  "amount_reversed": "500.00",
  "currency": "IDR",
  "reversal_reason": "MERCHANT_REQUEST",
  "principal_reversed": "450.00",
  "interest_reversed": "40.00",
  "penalty_reversed": "10.00",
  "reversed_at": "2025-01-16T09:00:00Z"
}
```

---

### DRAWDOWN_SETTLED

**Trigger:** A drawdown on a statement-based (revolving) account is successfully settled.

**Payload Schema:**

```json
{
  "drawdown_id": "uuid",
  "transaction_id": "uuid",
  "account_id": "uuid",
  "amount": 100.00,
  "status": "SETTLED"
}
```

---

## 🔗 7. See Also

- [Multi-Tenant Onboarding Guide](./multi-tenant.md) — Understand how `company_id` isolates tenant data
- [Sandbox Testing Guide](./sandbox-testing.md) — Test webhook delivery and event processing in a local environment
