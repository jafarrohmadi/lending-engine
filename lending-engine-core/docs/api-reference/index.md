# API Reference

`lending-engine-core` exposes a REST API for the full credit account lifecycle â€” origination, disbursement, repayment, reversal, and operational management.

---

## Common Headers

Every API request mutating state or retrieving tenant-specific data must include the following headers:

| Header | Type | Required | Description |
| :--- | :--- | :--- | :--- |
| `X-Company-Id` | `string (UUID)` | Yes | Identifies the tenant company. Scopes all query and mutation actions. |
| `X-Idempotency-Key` | `string (UUID)` | Yes (mutations) | Prevents duplicate processing of mutating operations. |

---

## Interactive Documentation

Two interactive interfaces are available when the service is running:

- **Scalar** (`/scalar`): Modern, clean interface with multi-language code snippets.
- **Swagger UI** (`/swagger/index.html`): Standard OpenAPI browser.

OpenAPI spec files:
- [openapi.yaml](./openapi.yaml)
- [openapi.json](./openapi.json)

---

## Endpoint Reference

### Accounts (/api/v1/credit-accounts)

| Method | Path | Description |
| :--- | :--- | :--- |
| `POST` | `/api/v1/credit-accounts` | Create a new credit account from a product template |
| `GET` | `/api/v1/credit-accounts/{id}` | Read account detail, balances, state |
| `POST` | `/api/v1/credit-accounts/{id}/disburse` | Disburse the loan â€” transitions account to `ACTIVE` and generates schedules |
| `GET` | `/api/v1/credit-accounts/{id}/payments` | List payments for a credit account |
| `POST` | `/api/v1/credit-accounts/{id}/payments` | Record a repayment â€” applies waterfall FIFO allocation |
| `GET` | `/api/v1/credit-accounts/{id}/schedule` | List installment schedules |
| `GET` | `/api/v1/credit-accounts/{id}/transactions` | Ledger transaction history |
| `GET` | `/api/v1/credit-accounts/{id}/statements` | Billing statements (STATEMENT_BASED only) |
| `GET` | `/api/v1/credit-accounts/{id}/early-settlement-quote` | Get early settlement quote |
| `POST` | `/api/v1/credit-accounts/{id}/early-settle` | Execute early settlement |
| `POST` | `/api/v1/credit-accounts/{id}/restructure` | Restructure / Reamortize |
| `PATCH` | `/api/v1/credit-accounts/{id}/freeze` | Admin freeze account (halts drawdowns and EOD accruals) |
| `PATCH` | `/api/v1/credit-accounts/{id}/unfreeze` | Admin unfreeze account |
| `POST` | `/api/v1/credit-accounts/{id}/write-off` | Manually write-off account |

---

### Drawdowns (/api/v1/credit-accounts/{id}/drawdowns)

| Method | Path | Description |
| :--- | :--- | :--- |
| `POST` | `/api/v1/credit-accounts/{id}/drawdowns/authorize` | Reserve credit limit for a VCC card swipe or merchant checkout |
| `POST` | `/api/v1/credit-accounts/{id}/drawdowns/{drawdown_id}/settle` | Settle (capture) an authorized drawdown â€” commits funds to account balance |

---

### EOD Operations (/api/v1/eod)

| Method | Path | Description |
| :--- | :--- | :--- |
| `POST` | `/api/v1/eod/calculate` | Trigger daily End-of-Day (EOD) batch processing |

---

### Payments (/api/v1/payments)

| Method | Path | Description |
| :--- | :--- | :--- |
| `POST` | `/api/v1/payments/{id}/reverse` | Reverse a completed payment (chargeback/dispute) â€” unwinds allocations |

---

### Products (/api/v1/products)

| Method | Path | Description |
| :--- | :--- | :--- |
| `POST` | `/api/v1/products` | Create a credit product template (defines interest, tenor, repayment structure) |
| `GET` | `/api/v1/products` | List all credit product templates for the company |
| `GET` | `/api/v1/products/{id}` | Get detail of a specific credit product template |

---

### Companies (/api/v1/companies)

| Method | Path | Description |
| :--- | :--- | :--- |
| `POST` | `/api/v1/companies` | Register a new tenant company |

---

### Webhooks (/api/v1/webhooks)

| Method | Path | Description |
| :--- | :--- | :--- |
| `POST` | `/api/v1/webhooks` | Register an outbound webhook URL for async event delivery |

---

### Funding Sources (/api/v1/funding)

| Method | Path | Description |
| :--- | :--- | :--- |
| `POST` | `/api/v1/funding` | Register a funding source for disbursement payouts |

---

### Transactions (/api/v1/transactions)

| Method | Path | Description |
| :--- | :--- | :--- |
| `POST` | `/api/v1/transactions` | Create a manual ledger transaction (drawdown for auth-capture flow) |

---

### Simulation (/public/v1/calculate)

| Method | Path | Description |
| :--- | :--- | :--- |
| `POST` | `/public/v1/calculate` | Stateless public simulation calculation (bypasses tenant/auth) |

---

### Journal Entries (/api/v1/journal-entries)

| Method | Path | Description |
| :--- | :--- | :--- |
| `GET` | `/api/v1/journal-entries` | Query double-entry ledger records filtered by company, account, and date range |

---

## Known Gaps (Planned)

The following endpoints are architecturally necessary but not yet implemented. They are tracked as backlog items:

| Method | Path | Priority | Notes |
| :--- | :--- | :--- | :--- |



