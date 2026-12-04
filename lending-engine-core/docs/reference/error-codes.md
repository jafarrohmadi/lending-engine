# Error Codes Reference

This reference documents the standard error response envelope returned by `lending-engine-core`, all HTTP status codes in use, domain-specific error codes, and the retry/idempotency behavior for client requests.

---

## 🚨 1. Error Envelope

Every non-`2xx` response body from `lending-engine-core` follows this standard JSON structure (as also detailed in the [Multi-Tenant Integration Guide](../guides/multi-tenant.md)):

```json
{
  "error_code": "INVALID_ACCOUNT_STATE",
  "message": "Account must be in ACTIVE or IN_ARREARS state to perform early settlement.",
  "request_id": "req-uuid-abc-123"
}
```

| Field | Type | Description |
| :--- | :--- | :--- |
| `error_code` | `string` | Machine-readable domain error identifier. Use this field to branch your error handling logic. |
| `message` | `string` | Human-readable explanation of the error. Suitable for developer logs; do not display to end users verbatim. |
| `request_id` | `string` (UUID) | Unique identifier for the server-side request, present in all responses (including successes). Include this in bug reports and support tickets. |

The `request_id` is always present in all responses (including `2xx`) to facilitate tracing.

---

## 📋 2. HTTP Status Reference

| HTTP Status | Name | Error Class & Meaning |
| :--- | :--- | :--- |
| `200` | OK | Successful read, or a retried idempotent mutation returning the original response. |
| `201` | Created | Successful resource creation (accounts, products, companies, webhooks, etc.). |
| `400` | Bad Request | Malformed request body — missing required fields, wrong data types, or constraint violations (e.g. invalid JSON). |
| `401` | Unauthorized | Missing or invalid `X-Company-Id` header, or invalid Bearer API key. The tenant cannot be identified. |
| `404` | Not Found | The requested resource does not exist — account, product, company, or drawdown ID not found. |
| `409` | Conflict | Idempotency conflict — an `X-Idempotency-Key` was reused with different request parameters. |
| `422` | Unprocessable Entity | Business rule violation — request is syntactically valid but semantically incorrect (e.g. invalid state transition, insufficient credit limit). |
| `500` | Internal Server Error | Unexpected server-side error. Retry with exponential backoff; if the error persists, include the `request_id` in a support ticket. |

---

## 🗂️ 3. Domain Error Codes

### Tenant Isolation Errors

| Error Code | HTTP Status | Description | Example Scenario & Action |
| :--- | :--- | :--- | :--- |
| `MISSING_COMPANY_ID` | `401` | The request did not include the required `X-Company-Id` header. | Scenario: Client calls `POST /api/v1/credit-accounts` but forgets to set the `X-Company-Id` header. Action: Add the header containing a valid company UUID. |
| `INVALID_COMPANY_ID` | `401` | The `X-Company-Id` header value is present but is not a valid UUID format. | Scenario: Client sets `X-Company-Id: mycompany` (non-UUID format). Action: Verify and set the header value to a well-formed UUID string. |
| `COMPANY_NOT_FOUND` | `404` | The `X-Company-Id` header value does not correspond to any registered company. | Scenario: Client passes a valid UUID format header, but the UUID is not registered in the system database. Action: Register the tenant first or verify the ID. |

### Account & State Transition Errors

| Error Code | HTTP Status | Description | Example Scenario & Action |
| :--- | :--- | :--- | :--- |
| `INVALID_ACCOUNT_STATE` | `422` | The requested operation is not permitted for the account's current state. | Scenario: Client attempts a drawdown on an account that is still in `PENDING` or `FROZEN` state. Action: Check account state before mutating. |
| `ACCOUNT_ALREADY_CLOSED` | `422` | The operation failed because the account has already been closed. | Scenario: Client attempts to record a payment or calculate EOD on a `CLOSED` account. Action: Block further mutations on closed accounts. |
| `ACCOUNT_NOT_FOUND` | `404` | No credit account exists with the provided ID under the current tenant. | Scenario: Client queries `GET /api/v1/credit-accounts/non-existent-uuid`. Action: Verify the account UUID and the `X-Company-Id` header context. |
| `MAX_RESTRUCTURE_EXCEEDED` | `422` | The account has already reached the configured maximum number of restructures. | Scenario: Client attempts to restructure a loan that has already been restructured `max_restructure_count` times. Action: A new restructure request cannot be processed. Contact an administrator or use another workflow if additional restructuring is required. |

#### Detailed Error Specification: `MAX_RESTRUCTURE_EXCEEDED`
- **Description**: The credit account has already reached the maximum restructure limit configured by its product.
- **Business Meaning**: Loan restructuring is a policy-driven concession that modifies original loan terms (e.g., tenor extensions). To manage credit risk and avoid perpetual rollover of non-performing loans, products impose a hard limit (`max_restructure_count`) on how many times an account can be restructured. Once this limit is reached, no further restructures are allowed.
- **Typical Causes**:
  - A customer has repeatedly failed to meet repayment terms, and the operations team has already restructured the account up to the configured limit.
  - The product template has a restrictive restructure policy (e.g., `max_restructure_count = 1`), and the user attempts a second restructuring action.
- **Example Scenario**: An account has been restructured once (`restructure_count = 1`). The product's `max_restructure_count` is `1`. A client issues a `POST /api/v1/credit-accounts/{account_id}/restructure` request. The engine rejects it.
- **Recommended Client Action**: A new restructure request cannot be processed. Contact an administrator or use another workflow if additional restructuring is required. Keep the user interface from presenting a restructuring option if `account.restructure_count >= product.max_restructure_count`.
- **Sample JSON Response**:
  ```json
  {
    "success": false,
    "error": {
      "code": "MAX_RESTRUCTURE_EXCEEDED",
      "message": "account has reached the maximum allowed restructure count (current=1, limit=1)"
    }
  }
  ```


### Settlement & Payment Errors

| Error Code | HTTP Status | Description | Example Scenario & Action |
| :--- | :--- | :--- | :--- |
| `SETTLEMENT_AMOUNT_MISMATCH` | `422` | The provided repayment amount does not match the quote amount requested for early settlement. | Scenario: Client calls early-settle with a repayment amount of $1000 but the current quote is $1050. Action: Get a fresh quote and pass the exact amount. |
| `PAYMENT_NOT_REVERSIBLE` | `422` | The payment transaction cannot be reversed (e.g., already reversed or out of timeframe). | Scenario: Client attempts to reverse a payment that has already been reversed, or is too old. Action: Verify the payment state prior to reversal. |
| `PAYMENT_NOT_FOUND` | `404` | No payment record exists with the provided ID under the current tenant. | Scenario: Client attempts to reverse a non-existent payment ID. Action: Check the database or verify the payment ID. |

### Credit Limit & Drawdown Errors

| Error Code | HTTP Status | Description | Example Scenario & Action |
| :--- | :--- | :--- | :--- |
| `INSUFFICIENT_CREDIT_LIMIT` | `422` | The requested drawdown amount exceeds the account's available credit limit. | Scenario: Client requests a drawdown of $5000 on an account with only $2000 available limit. Action: Reject the drawdown or increase the limit. |
| `DRAWDOWN_NOT_FOUND` | `404` | No drawdown record exists with the provided ID under the current tenant. | Scenario: Client attempts to settle a drawdown with a non-existent drawdown ID. Action: Check the drawdown ID. |

### Idempotency & General Errors

| Error Code | HTTP Status | Description | Example Scenario & Action |
| :--- | :--- | :--- | :--- |
| `IDEMPOTENCY_CONFLICT` | `409` | The `X-Idempotency-Key` was previously used for a different request payload. | Scenario: Client retries a request with the same idempotency key but changed body parameters. Action: Always use a fresh UUID for new requests. |
| `VALIDATION_ERROR` | `400` | The request body failed input validation rules. | Scenario: Client passes a negative amount or a missing required field. Action: Correct the input parameters and resubmit. |
| `SERVER_ERROR` | `500` | An unexpected internal error occurred on the server side. | Scenario: Database connection timeout or unexpected runtime panic. Action: Check logs with the returned `request_id`. |

---

## 🔁 4. Idempotency Behavior

All mutating endpoints (`POST`) require the `X-Idempotency-Key` header. The server stores the outcome of each request keyed on `(X-Company-Id, X-Idempotency-Key)`.

### Same Key, Same Parameters → `200` (Original Response)

When a request is retried with the **same `X-Idempotency-Key`** and **identical request parameters**, the server returns the **original response** with HTTP `200`, regardless of the original status code. No duplicate processing occurs.

```bash
# First call — creates the payment (HTTP 201)
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-333/payments \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: payment-idem-key-001" \
  -d '{
    "amount": "500.00",
    "payment_method": "VA",
    "external_reference": "TX-PAY-888"
  }'

# Retried call with same key and same body — returns original response (HTTP 200)
curl -X POST http://localhost:8080/api/v1/credit-accounts/account-uuid-333/payments \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: company-uuid-111" \
  -H "X-Idempotency-Key: payment-idem-key-001" \
  -d '{
    "amount": "500.00",
    "payment_method": "VA",
    "external_reference": "TX-PAY-888"
  }'
```

The second call returns HTTP `200` with the same payment record. No double charge occurs.

### Same Key, Different Parameters → `409` (`IDEMPOTENCY_CONFLICT`)

When a request is retried with the **same `X-Idempotency-Key`** but **different request parameters**, the server rejects the request with HTTP `409` and error code `IDEMPOTENCY_CONFLICT`.

```json
{
  "error_code": "IDEMPOTENCY_CONFLICT",
  "message": "Idempotency key 'payment-idem-key-001' was previously used with different request parameters.",
  "request_id": "req-uuid-xyz-789"
}
```

---

## 🛡️ 5. Retry Guidance

When integrating with `lending-engine-core`, clients should use the following classification to determine if a failed request is safe to retry.

| HTTP Status | Safe to Retry? | Retry Strategy | Explanation |
| :--- | :--- | :--- | :--- |
| `400` (Bad Request) | **No** | Do not retry. Modify request payload. | The request is syntactically invalid. Retrying without changing the request body will result in the same error. |
| `401` (Unauthorized) | **No** | Do not retry. Fix headers/credentials. | Authentication failed. Check your `X-Company-Id` or API keys. |
| `404` (Not Found) | **No** | Do not retry. Verify resource ID. | The resource does not exist. Verify the ID or state of the resource. |
| `409` (Conflict) | **No** | Do not retry. Generate new key. | An idempotency key conflict occurred. Generate a new key for a new request. |
| `422` (Unprocessable Entity) | **No** | Do not retry. Check business rules. | Business rule violation. The account state or limit is preventing this action. |
| `500` / `502` / `503` / `504` | **Yes** | Retry with exponential backoff and jitter. | Temporary infrastructure issues or timeouts. Safe to retry using the **same** `X-Idempotency-Key`. |
| Connection Timeout | **Yes** | Retry with the **same** `X-Idempotency-Key`. | Network issue. Safe to retry using the same key to avoid duplicate transactions. |

---

## 👀 See Also

- [API Reference](../api-reference/index.md) — full endpoint listing including required headers
- [Multi-Tenant Guide](../guides/multi-tenant.md) — `X-Company-Id` header, tenant registration, and `401`/`404` error contexts

---

## Added in the bug-fix pass

| HTTP | Code | When |
| :--- | :--- | :--- |
| 404 | `RESOURCE_NOT_FOUND` | The record does not exist **or belongs to another company**. The two are not distinguishable on purpose. |
| 409 | `IDEMPOTENCY_IN_PROGRESS` | A request with the same `X-Idempotency-Key` is still being processed. |
| 422 | `IDEMPOTENCY_KEY_REUSED` | The key was already used for a different method, path or body. |
| 503 | `IDEMPOTENCY_UNAVAILABLE` | The key store could not be reached; nothing was executed. Retry with the same key. |
| 503 | `AUTH_UNAVAILABLE` | Token revocation could not be checked; retry shortly. |
| 422 | `VALIDATION_ERROR` | Rule violations the caller can fix: payment currency differs from the account, over-limit drawdown, settling an unknown, already settled or over-amount drawdown, drawdown on a non-revolving account, early-settlement amount different from the quote, invalid restructure terms, a manual transaction of a type that must use its own operation, a payment that cannot be reversed automatically, an unsafe webhook URL. |
| 207 | n/a | `POST /eod/calculate` finished but some accounts failed; the body lists them. |
| 403 | `FORBIDDEN` | `GET /journal-entries?company_id=` for a company other than your own (non-ADMIN). |
