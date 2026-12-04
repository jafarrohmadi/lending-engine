# lending-engine-core

**The lending engine for fintech teams who are tired of building it from scratch.**

`lending-engine-core` is a source-available Lending Engine — a production-grade financial infrastructure layer that handles the hard parts of lending: installment schedules, payment allocation, double-entry ledger, penalty accrual, and credit lifecycle management. It supports **Term Loans**, **BNPL**, and **Revolving VCC (Virtual Credit Card)** out of the box.

Stop rebuilding your lending engine. Ship your product instead.

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](../LICENSE)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](http://makeapullrequest.com)

---

## 📖 Documentation

The core architecture, business rules, and API designs are fully documented in our `docs/` directory:

**Architecture:**
1. [**Business Logic & Rules**](docs/architecture/business-rules.md) - Repayment waterfalls, EOD schedulers, OJK 100% cap rule, overpayment handling, and double-entry ledger mechanics.
2. [**Database Schema & ERD**](docs/architecture/erd.md) - Core ERD (with `DECIMAL(20,4)` precision), Sequence Diagrams, and Double-Entry transaction types.
3. [**State Machines**](docs/architecture/state-machines.md) - Explicit state transitions for account and disbursement lifecycles (including `FROZEN`, `CANCELLED`, `FORCE_SETTLED`).
4. [**Domain-Driven Design Layout**](docs/architecture/ddd-layout.md) - Sub-package structure, classifications (aggregates, entities, services), and acyclic dependency rules.

**API Reference:**
4. [**API Reference Index**](docs/api-reference/index.md) - Full endpoint listing with Common Headers and Known Gaps.
5. [**OpenAPI Spec (YAML)**](docs/api-reference/openapi.yaml) - Complete YAML specification for all REST endpoints (also in [JSON](docs/api-reference/openapi.json)).

**Integration Guides:**
6. [**Term Loan Guide**](docs/guides/term-loan.md) - Installment-based integration walkthrough
7. [**KPR / Mortgage Guide**](docs/guides/kpr-mortgage.md) - Long-tenor mortgage product configuration and lifecycle
8. [**BNPL Guide**](docs/guides/bnpl.md) - Bullet repayment (Buy Now Pay Later) with late detection and closure
9. [**VCC Guide**](docs/guides/vcc.md) - Virtual Credit Card revolving credit with statement billing
10. [**Early Settlement & Restructure**](docs/guides/early-settlement.md) - Early payoff quotes, execution, and loan restructuring
11. [**Multi-Tenant Guide**](docs/guides/multi-tenant.md) - Tenant registration, data isolation, and authentication
12. [**Webhook Events**](docs/guides/webhook-events.md) - All 9 domain events with triggers and JSON payload schemas
13. [**GL Mapping Guide**](docs/guides/gl-mapping.md) - Double-entry General Ledger configuration and event matrix
14. [**Sandbox Testing**](docs/guides/sandbox-testing.md) - Docker Compose setup and end-to-end test scenarios

**Reference:**
15. [**Product Configuration**](docs/reference/product-configuration.md) - All product fields for INSTALLMENT, BULLET, and STATEMENT structures
16. [**Error Codes**](docs/reference/error-codes.md) - HTTP status codes, domain errors, and idempotency behavior

---

## The Problem

Every fintech team building a paylater, installment, or embedded lending product faces the same brutal reality:

- **Mambu** starts at $5,000/month — too expensive for early-stage startups
- **Apache Fineract** is free but takes weeks to configure and has terrible developer experience
- **Building from scratch** takes 3–6 months, is full of edge cases, and breaks in production

The gap between "build it yourself" and "pay enterprise pricing" is where most fintech startups get stuck.

`lending-engine-core` fills that gap.

---

## What lending-engine-core Handles

- **Installment Schedule Engine** — amortization with flat and declining balance interest, configurable repayment periods, early payoff calculation, and re-amortization on principal changes
- **Payment Allocation Engine** — configurable waterfall order (penalty → fee → interest → principal), FIFO multi-schedule allocation, partial payment handling, overpayment logic (advance payment or principal reduction)
- **Double-Entry Ledger** — immutable transaction records, reversal pattern (no soft deletes on financial data), running balance tracking, and full audit trail
- **Penalty & Interest Accrual** — daily EOD scheduler, days-past-due tracking, arrears tolerance period, progressive and flat penalty modes, and **OJK 100% cap enforcement**
- **Credit Lifecycle Management** — full state machine (PENDING → ACTIVE → OVERDUE → DEFAULT → CLOSED), `FROZEN` state for fraud/admin holds, disbursement and settlement handling, restructure with reamortization strategies
- **Multi-tenant Architecture** — full tenant isolation via `company_id`, API key management, webhook delivery with exponential backoff retry logic, rate limiting

---

## What lending-engine-core Does NOT Handle

Being explicit about scope matters in financial software:

- ❌ KYC / identity verification
- ❌ Credit scoring or underwriting decisions
- ❌ Payment collection (moving actual money)
- ❌ Regulatory compliance (OJK, MAS, CBN — your responsibility)
- ❌ Consumer-facing UI

`lending-engine-core` is a **pure financial engine**. You own the credit decision and money movement. We handle the math and the ledger.

---

## Quick Start

The stack is PostgreSQL 16, RabbitMQ 3.13, the Go core and the web console, run with Docker Compose from the repository root.

```bash
git clone https://github.com/yourusername/lending-engine.git   # use your own clone URL
cd lending-engine

# Compose reads these from the environment. Pick any password.
export POSTGRES_PASSWORD='change-me' DB_PASSWORD='change-me' PGPASSWORD='change-me'
export RABBITMQ_URL='amqp://guest:guest@rabbitmq:5672/'

docker compose up -d --build        # migrations in database/migrations run on start
./scripts/smoke-test.sh             # health, auth, RBAC and read endpoints
```

The console and API proxy are on `http://localhost:5175`, the core on `http://localhost:8080`.
If port 8080 or 5432 is taken, set `CORE_PORT` / `DB_PORT` before `docker compose up`.

To run the core on your machine instead (database and RabbitMQ from compose):

```bash
cd lending-engine-core
AUTH_REQUIRED=false go run ./cmd/http      # settings come from .env.yaml and environment variables
```

Authentication is **on by default**. `AUTH_REQUIRED=false` switches it off for local work and is ignored when `APP_ENV=production`.

**Units.** `interest_rate` is the annual rate as a fraction (`0.12` is 12% a year). `penalty_rate` is a fraction of the overdue principal per day (`0.001` is 0.1% a day). Money is sent and returned as decimal strings.

**Create your first credit account (every call below was run against the stack above):**

```bash
BASE=http://localhost:5175
COMPANY=00000000-0000-0000-0000-000000000001      # demo company created by the migrations

# 0. Sign in. Demo users are admin@crediq.id, ops@crediq.id, risk@crediq.id, auditor@crediq.id
#    with the password in DEMO_USER_PASS (default lending123) when demo seeding is on.
TOKEN=$(curl -s -X POST $BASE/api/v1/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"admin@crediq.id","password":"lending123"}' | python3 -c 'import sys,json; print(json.load(sys.stdin)["token"])')
H=(-H "Authorization: Bearer $TOKEN" -H "X-Company-Id: $COMPANY" -H 'Content-Type: application/json')

# 1. A funding source (disbursement needs one for the currency)
curl -s -X POST $BASE/api/v1/funding "${H[@]}" -H "X-Idempotency-Key: $(uuidgen)" \
  -d '{"name":"Main facility","type":"EQUITY","currency_code":"IDR","total_facility_limit":"1000000000"}'

# 2. A credit product
curl -s -X POST $BASE/api/v1/products "${H[@]}" -H "X-Idempotency-Key: $(uuidgen)" -d '{
  "name":"3-Month Paylater","repayment_structure":"INSTALLMENT_BASED","currency_code":"IDR",
  "min_loan_amount":"500000","max_loan_amount":"50000000","min_tenor":1,"max_tenor":12,
  "interest_rate":"0.12","interest_type":"DECLINING_BALANCE",
  "repayment_number_of_installments":3,"repayment_period_unit":"MONTHS",
  "penalty_rate":"0.001","repayment_allocation_order":"PENALTY,FEE,INTEREST,PRINCIPAL",
  "overpayment_handling":"ADVANCE_PAYMENT","days_in_year":"365","default_dpd_threshold":90}'

# 3. A credit account on that product (state PENDING, no schedule yet)
curl -s -X POST $BASE/api/v1/credit-accounts "${H[@]}" -H "X-Idempotency-Key: $(uuidgen)" \
  -d '{"credit_product_id":"<product id>","user_id":"user_123","currency_code":"IDR","credit_limit":"3000000"}'

# 4. Disburse: the account becomes ACTIVE and the schedule is generated
curl -s -X POST $BASE/api/v1/credit-accounts/<account id>/disburse "${H[@]}" -H "X-Idempotency-Key: $(uuidgen)"

# 5. Record a repayment
curl -s -X POST $BASE/api/v1/credit-accounts/<account id>/payments "${H[@]}" -H "X-Idempotency-Key: $(uuidgen)" \
  -d '{"amount":"1000000","currency_code":"IDR","payment_method":"BANK","payment_channel":"VA","external_reference":"ref-1"}'
```

Every `POST`, `PATCH`, `PUT` and `DELETE` needs an `X-Idempotency-Key`. Sending the same key and body again returns the first response (header `Idempotent-Replayed: true`) without repeating the action. Reusing a key for a different request is `422`; repeating while the first is still running is `409`.

---

## Core Architecture

```text
┌─────────────────────────────────────────────────────┐
│                  Your Application                    │
│         (Frontend / Mobile / Merchant App)           │
└─────────────────────┬───────────────────────────────┘
                      │ REST API
┌─────────────────────▼───────────────────────────────┐
│                 lending-engine-core API                      │
│                                                      │
│  ┌─────────────┐  ┌──────────────┐  ┌────────────┐  │
│  │   Loan      │  │  Installment │  │  Payment   │  │
│  │  Account    │  │   Schedule   │  │ Allocation │  │
│  │  Manager   │  │   Engine     │  │  Engine    │  │
│  └─────────────┘  └──────────────┘  └────────────┘  │
│                                                      │
│  ┌─────────────┐  ┌──────────────┐  ┌────────────┐  │
│  │  Double     │  │  EOD         │  │  Webhook   │  │
│  │  Entry      │  │  Scheduler   │  │  Delivery  │  │
│  │  Ledger    │  │  (Accrual)   │  │  Engine    │  │
│  └─────────────┘  └──────────────┘  └────────────┘  │
└─────────────────────────────────────────────────────┘
                      │
              ┌───────▼───────┐
              │     MySQL     │
              │  (your data,  │
              │  your server) │
              └───────────────┘
```

---

## Why Not Just Use Fineract?

We asked the same question. Here's what we found after building with it:

| | Apache Fineract | lending-engine-core |
|---|---|---|
| Setup time | Days to weeks | Under 30 minutes |
| Language | Java (Spring Boot) | Go |
| API design | SOAP-era REST | Modern REST |
| Developer experience | Complex, verbose | Simple, predictable |
| Lending products | Generic | BNPL, Term Loan, VCC first-class |
| Idempotency | Manual | Built-in |
| Multi-tenant | Complex setup | Native |
| Documentation | Sparse | Comprehensive |

---

## Production-Grade by Design

`lending-engine-core` is built with lessons learned from running real lending systems in production:

**Idempotency on all mutations**
Every repayment and disbursement endpoint requires `X-Idempotency-Key`. Double-clicks and network retries will never create duplicate transactions.

**Pessimistic locking on credit accounts**
All balance mutations use `SELECT ... FOR UPDATE` to prevent race conditions on concurrent repayment requests.

**Immutable ledger**
Financial transactions cannot be updated or deleted. Corrections use the REVERSAL pattern — the only correct approach for audit-compliant financial systems.

**DECIMAL precision**
All monetary values use `DECIMAL(20,4)` — never float or double. Financial rounding errors are not acceptable.

**OJK 100% Cap Enforcement**
Total accumulated interest + penalties will never exceed 100% of the loan principal. The EOD scheduler enforces this ceiling automatically.

---

## Hosted Version

Self-hosting `lending-engine-core` is free forever.

If you'd rather skip infrastructure management and go straight to building your product, we offer a fully managed hosted version:

| Plan | Price | Active Accounts | Support |
|---|---|---|---|
| **Free** | $0/month | 100 (sandbox only) | GitHub issues |
| **Starter** | $99/month | 1,000 | Email |
| **Growth** | $299/month | 10,000 | Priority email |
| **Scale** | $799/month | 100,000 | Dedicated Slack |
| **Enterprise** | Custom | Unlimited | SLA + dedicated support |

[Start free → ](https://crediq.dev)

The hosted version includes:
- Managed database with automated backups
- 99.9% uptime SLA
- Automatic security updates
- Ops dashboard for your team
- Webhook management UI
- Multi-environment support (sandbox + production)

**Sandbox is always free. Production requires a paid plan.**

---

## API Reference

Full API documentation: [docs.crediq.dev](https://docs.crediq.dev)

**Core endpoints:**

```text
POST   /api/v1/products                                         Create credit product
GET    /api/v1/products/{id}                                     Get credit product

POST   /api/v1/credit-accounts                                  Originate credit account + schedule
GET    /api/v1/credit-accounts/{id}                              Get credit account with balance
POST   /api/v1/credit-accounts/{id}/disburse                    Disburse term loan
POST   /api/v1/credit-accounts/{id}/payments                    Record repayment (idempotent)
GET    /api/v1/credit-accounts/{id}/transactions                Get transaction history
GET    /api/v1/credit-accounts/{id}/schedule                    Get installment schedule
GET    /api/v1/credit-accounts/{id}/statements                  Get billing statements (VCC)
GET    /api/v1/credit-accounts/{id}/early-settlement-quote      Get early settlement quote
POST   /api/v1/credit-accounts/{id}/early-settle                Execute early settlement
POST   /api/v1/credit-accounts/{id}/restructure                 Restructure / Reamortize

POST   /api/v1/credit-accounts/{id}/drawdowns/authorize         Authorize VCC drawdown
POST   /api/v1/credit-accounts/{id}/drawdowns/{dd_id}/settle    Settle drawdown

GET    /api/v1/journal-entries                                   Double-entry ledger
```

---

## ⚖️ License

`lending-engine-core` is licensed under the **Business Source License (BUSL) 1.1**.

### What does this mean in practice?

The source code and documentation are fully open and available for you to read, run, and test. However, there are restrictions on commercial use:

*   ✅ **You CAN:** Read the code, learn from the architecture, run it locally for testing, and contribute to the project.
*   ✅ **You CAN:** Use it internally for non-production environments, academic research, or building a Proof of Concept (PoC).
*   ❌ **You CANNOT:** Use this software in a **production environment** to provide Lending-as-a-Service, BNPL, or consumer credit products without a Commercial License or using our Hosted Version.

**Change Date:** On **January 1, 2030** (4 years from initial release), this license will automatically convert to the **Apache License 2.0**, becoming fully open-source with no commercial restrictions.

For commercial licensing inquiries or self-hosted production deployments, please contact `licensing@crediq.dev`.

---

*Built by fintech engineers. The business logic in this engine comes from real production systems — not academic exercises.*