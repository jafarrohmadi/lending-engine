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

Every webhook event is delivered as an HTTP POST request with a JSON body containing a **delivery envelope**. The envelope wraps the event data and includes metadata:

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

- **Max Retries**: 10 attempts
- **Initial Delay**: 5 seconds
- **Backoff Multiplier**: 2x (exponential)
- **Max Delay**: 3600 seconds (1 hour)
- **Timeout per Request**: 30 seconds

**Retry Sequence:**
1. Attempt 1: immediate
2. Attempt 2: +5s delay
3. Attempt 3: +10s delay
4. Attempt 4: +20s delay
5. Attempt 5: +40s delay
6. ... (continues doubling up to 1 hour max)
7. Attempt 10: final retry at max delay

**Dead-Letter Handling:**

After 10 failed attempts, the event is moved to a `dead_letter_events` table and no further delivery is attempted. A diagnostic record is preserved for manual investigation. The receiving system can query the dead-letter log to identify and reprocess failed events.

**Acknowledgment:**

A successful delivery is confirmed when the receiving endpoint returns HTTP status `200–299`. Any other status code (3xx, 4xx, 5xx) or network timeout triggers a retry.

---

## 🔐 5. Signature Validation

Every webhook request includes an `X-Signature` header containing an HMAC-SHA256 signature. Use this to verify the request authenticity and integrity.

**Signature Generation (server-side, for reference):**

```
payload_body = raw HTTP body (before JSON parsing)
timestamp = request header X-Timestamp (ISO 8601 format)
signature = HMAC-SHA256(secret, timestamp + "." + payload_body)
Header: X-Signature: sha256={hex_encoded_signature}
```

**Verification Example (Node.js):**

```javascript
const crypto = require('crypto');

function verifyWebhookSignature(req, secret) {
  const signature = req.headers['x-signature'];
  const timestamp = req.headers['x-timestamp'];
  const body = req.rawBody; // raw unparsed body

  if (!signature || !timestamp || !body) {
    return false;
  }

  // Reconstruct the signed message
  const signedMessage = timestamp + '.' + body;

  // Generate expected signature
  const expected = 'sha256=' + crypto
    .createHmac('sha256', secret)
    .update(signedMessage)
    .digest('hex');

  // Constant-time comparison to prevent timing attacks
  return crypto.timingSafeEqual(
    Buffer.from(signature),
    Buffer.from(expected)
  );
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
from datetime import datetime

def verify_webhook_signature(headers, body, secret):
    signature = headers.get('X-Signature', '')
    timestamp = headers.get('X-Timestamp', '')

    if not signature or not timestamp:
        return False

    # Reconstruct the signed message
    signed_message = f"{timestamp}.{body.decode() if isinstance(body, bytes) else body}"

    # Generate expected signature
    expected = 'sha256=' + hmac.new(
        secret.encode(),
        signed_message.encode(),
        hashlib.sha256
    ).hexdigest()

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
  "account_id": "uuid",
  "company_id": "uuid",
  "statement_id": "uuid",
  "billing_cycle": "2025-01",
  "cut_off_date": "2025-01-25",
  "due_date": "2025-02-15",
  "total_drawdowns": "2500.00",
  "interest_charged": "50.00",
  "fees_charged": "10.00",
  "total_amount_due": "2560.00",
  "minimum_payment_due": "256.00",
  "available_credit_after": "2440.00",
  "issued_at": "2025-01-25T01:00:00Z"
}
```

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
