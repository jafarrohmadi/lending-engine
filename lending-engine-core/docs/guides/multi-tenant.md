# Multi-Tenant Integration Guide

This guide explains how `lending-engine-core` supports multiple independent lending companies in a single deployment, how to register a new tenant, and how to authenticate and isolate tenant data correctly.

---

## 🏗️ 1. Architecture Overview

`lending-engine-core` uses **single-database multi-tenancy**. All tenants share the same PostgreSQL database, but every business entity (accounts, products, journal entries, events) is partitioned by a `company_id` column that acts as the tenant partition key.

Key properties of this model:

- **Data isolation at the query layer** — every query automatically filters by `company_id`. A tenant can never read or mutate data belonging to another tenant.
- **Shared infrastructure** — one deployed service instance handles all tenants. There is no per-tenant schema or database instance.
- **UUID-based tenant identifier** — the `company_id` is a UUID assigned at registration and must be passed in every mutating request via the `X-Company-Id` HTTP header.

```
┌─────────────────────────────────────────────────────┐
│                  lending-engine-core service                 │
│                                                      │
│  Tenant A (company_id: aaa-...)                     │
│  ├── credit_accounts   (company_id = aaa-...)       │
│  ├── products          (company_id = aaa-...)       │
│  ├── journal_entries   (company_id = aaa-...)       │
│  └── outbox_events     (company_id = aaa-...)       │
│                                                      │
│  Tenant B (company_id: bbb-...)                     │
│  ├── credit_accounts   (company_id = bbb-...)       │
│  ├── products          (company_id = bbb-...)       │
│  ├── journal_entries   (company_id = bbb-...)       │
│  └── outbox_events     (company_id = bbb-...)       │
└─────────────────────────────────────────────────────┘
```

---

## 🏢 2. Tenant Registration

Register a new tenant by calling `POST /api/v1/companies`. This creates a company record and returns the `company_id` UUID that you will use on all subsequent API calls.

**Required fields:**

| Field    | Type   | Description                                      |
|----------|--------|--------------------------------------------------|
| `name`   | string | Display name of the lending company              |
| `status` | string | Initial status — use `"ACTIVE"` for new tenants  |

```bash
curl -X POST http://localhost:8080/api/v1/companies \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Koperasi Maju Sejahtera",
    "status": "ACTIVE"
  }'
```

**Example response:**

```json
{
  "company_id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
  "name": "Koperasi Maju Sejahtera",
  "status": "ACTIVE",
  "created_at": "2024-01-15T08:00:00Z"
}
```

Store the `company_id` — it is required in the `X-Company-Id` header for every mutating request.

---

## 🔑 3. X-Company-Id Header

Every request that creates or modifies data **must** include the `X-Company-Id` header with a valid tenant UUID.

```
X-Company-Id: f47ac10b-58cc-4372-a567-0e02b2c3d479
```

**Example — originating a credit account for a tenant:**

```bash
curl -X POST http://localhost:8080/api/v1/credit-accounts \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: f47ac10b-58cc-4372-a567-0e02b2c3d479" \
  -H "X-Idempotency-Key: origination-key-001" \
  -d '{
    "company_id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
    "credit_product_id": "product-uuid-001",
    "user_id": "customer-user-001",
    "credit_limit": "10000000.00"
  }'
```

### Error Responses

| Scenario                                   | HTTP Status | Error Code            | Description                                                    |
|--------------------------------------------|-------------|-----------------------|----------------------------------------------------------------|
| `X-Company-Id` header is missing           | `401`       | `MISSING_COMPANY_ID`  | The request did not include the required `X-Company-Id` header |
| `X-Company-Id` value is not a valid UUID   | `401`       | `INVALID_COMPANY_ID`  | The header value is present but malformed                      |
| No company record found for the given UUID | `404`       | `COMPANY_NOT_FOUND`   | The UUID is well-formed but does not match any registered tenant |

Example error envelope:

```json
{
  "error_code": "COMPANY_NOT_FOUND",
  "message": "no company found for the provided X-Company-Id",
  "request_id": "req-abc-123"
}
```

---

## 🔒 4. Tenant Data Isolation

The following core tables are scoped by `company_id`. A query executed in the context of Tenant A will never return rows belonging to Tenant B.

| Table              | Isolation Column | Description                                                  |
|--------------------|------------------|--------------------------------------------------------------|
| `credit_accounts`  | `company_id`     | All loan and revolving credit accounts                       |
| `credit_products`  | `company_id`     | Credit product definitions (interest rate, tenor, structure) |
| `journal_entries`  | `company_id`     | Double-entry GL records generated per transaction            |
| `outbox_events`    | `company_id`     | Domain events queued for webhook delivery                    |

This means:

- A product created under Tenant A **cannot** be used to originate accounts under Tenant B.
- A payment recorded on an account belonging to Tenant A **will not** appear in Tenant B's journal entries.
- Webhook events emitted by Tenant A's EOD batch are delivered only to webhooks registered under Tenant A.

---

## 💰 5. Funding Source Registration

Before accounts under a tenant can be disbursed, the tenant must have at least one **funding source** registered. The funding source tells `lending-engine-core` where the disbursement capital originates from.

**Required fields:**

| Field | Type | Description |
|-------|------|-------------|
| `name` | string | Display name of the funding source |
| `type` | string | Source type: `BANK`, `INSTITUTIONAL`, or `PEER_TO_PEER` |
| `currency_code` | string | ISO 4217 currency code (3 chars, e.g., `"IDR"`) |
| `total_facility_limit` | string (decimal) | Total facility limit available from this source |

```bash
curl -X POST http://localhost:8080/api/v1/funding \
  -H "Content-Type: application/json" \
  -H "X-Company-Id: f47ac10b-58cc-4372-a567-0e02b2c3d479" \
  -H "X-Idempotency-Key: funding-setup-001" \
  -d '{
    "name": "BCA Escrow Account",
    "type": "BANK",
    "currency_code": "IDR",
    "total_facility_limit": "10000000000.00"
  }'
```

**Example response:**

```json
{
  "id": "fd-uuid-9876",
  "company_id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
  "name": "BCA Escrow Account",
  "type": "BANK",
  "currency_code": "IDR",
  "total_facility_limit": "10000000000.00",
  "utilized_facility": "0.0000",
  "created_at": "2024-01-15T08:05:00Z"
}
```

**Relation to disbursement routing:**

When `POST /api/v1/credit-accounts/{id}/disburse` is called, the engine retrieves all registered funding sources for the tenant matching the account's currency. It splits the disbursed amount proportionally across those funding sources based on their total facility limits, creates corresponding funding allocation records, and increments the utilized facility on the funding sources. If no funding source is registered for the account's currency, the disbursement will fail with a `422` error.

---

## 🔐 6. Authentication

### Self-Hosted Deployments

For self-hosted deployments where the caller already controls network access, the `X-Company-Id` header alone is used to identify the tenant. No API key is required.

### Hosted / SaaS Deployments

For hosted deployments where multiple organizations share a public API endpoint, **both** authentication factors are required on every request:

| Header          | Value                      | Description                                      |
|-----------------|----------------------------|--------------------------------------------------|
| `Authorization` | `Bearer <api_key>`         | API key issued to the tenant at onboarding       |
| `X-Company-Id`  | `<company_uuid>`           | Tenant UUID returned by `POST /api/v1/companies` |

Example request with full authentication headers:

```bash
curl -X POST http://api.crediq.example.com/api/v1/credit-accounts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer sk_live_abc123xyz" \
  -H "X-Company-Id: f47ac10b-58cc-4372-a567-0e02b2c3d479" \
  -H "X-Idempotency-Key: origination-key-hosted-001" \
  -d '{
    "company_id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
    "credit_product_id": "product-uuid-001",
    "user_id": "customer-user-001",
    "credit_limit": "5000000.00"
  }'
```

The API key is scoped to a single tenant. Even if a caller provides a valid API key with an `X-Company-Id` belonging to a different tenant, the request is rejected with `401 UNAUTHORIZED`.

---

## 🔗 7. See Also

- [Getting Started](../getting-started.md) — Local setup, Docker Compose, and first API call
- [Webhook Events](./webhook-events.md) — Subscribe to tenant-scoped domain events
- [GL Mapping](./gl-mapping.md) — Configure journal entry generation per tenant
