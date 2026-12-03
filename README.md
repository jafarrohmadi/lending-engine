# Lending Engine (`crediq.id`)

**Production-grade Core Lending Engine & Interactive Credit/Ledger Operations Console.**

Live Production: **https://crediq.id** · Swagger API Docs: **https://crediq.id/docs**

### Skeleton Crew: 1 Lean Core Foundation, 2 Distinct Live Applications

Built as a lean, reusable financial skeleton (`lending-engine-core`), this repository demonstrates versatility through **two separate consumer/B2B applications** in dedicated folders powered by the exact same core engine and shared Double-Entry General Ledger:

| Application | Repo Folder | Live URL | Lending Model |
| :--- | :--- | :--- | :--- |
| **App 1: KiraPay BNPL Checkout** | [`apps/bnpl-checkout/`](apps/bnpl-checkout/) | **https://crediq.id/bnpl/** | Consumer e-commerce PayLater (`BULLET` 30-day & `INSTALLMENT` 3x/6x, live schedule + FIFO repayment) |
| **App 2: VaultCard Corporate VCC** | [`apps/vcc-corporate/`](apps/vcc-corporate/) | **https://crediq.id/vcc/** | B2B revolving Virtual Credit Cards (`STATEMENT_BASED`, 2-phase Authorize & Settle drawdowns, card freeze/unfreeze) |
| **Core Operations & GL Console** | [`lending-engine-ui/`](lending-engine-ui/) | **https://crediq.id/** | Multi-tenant ops console inspecting accounts & balanced double-entry journals (`Σ DR = Σ CR`) from both apps |

`lending-engine` is a full-stack financial lending infrastructure monorepo built in **Go (DDD + CQRS)** and **React/TypeScript**, supporting **Term Loans (Installment)**, **BNPL (Bullet)**, **KPR / Mortgage**, and **Revolving Virtual Credit Cards (`STATEMENT_BASED`)** with immutable double-entry General Ledger accounting, FIFO repayment waterfalls, EOD batch processing, and OJK 100% total-cost cap enforcement.

---

## System Architecture

### 1. High-Level Runtime Topology

```mermaid
flowchart LR
    Client["Web Browser / External Client"]

    subgraph Edge["Edge Layer (Host Ports 80/443)"]
        Caddy["Caddy 2.8<br/>Auto TLS · HSTS · HTTP/3"]
    end

    subgraph InternalNet["Isolated Docker Network (lending-net)"]
        UI["lending-engine-ui<br/>Nginx 1.27 + React/Vite SPA"]
        Core["lending-engine-core<br/>Go 1.26 · Chi · Uber FX"]
        PG[("PostgreSQL 16<br/>Ledger · Accounts · Schedules<br/>DECIMAL(20,4)")]
        RMQ[["RabbitMQ 3.13<br/>eod.process + DLQ"]]
    end

    Client -->|"HTTPS (crediq.id)"| Caddy
    Caddy --> UI
    UI -->|"/api/* · /public/* · /health"| Core
    Core -->|"ACID Transactions"| PG
    Core -->|"Async EOD & Events"| RMQ
    RMQ -->|"EOD Worker Consumer"| Core
```

### 2. Core Engine Clean / DDD Architecture (`lending-engine-core`)

`lending-engine-core` follows **Domain-Driven Design (DDD)** and **CQRS** with strict acyclic dependency boundaries and dependency injection via **Uber FX**:

```mermaid
flowchart TB
    subgraph Delivery["Delivery Layer (api/ + internal/delivery/rest)"]
        Router["Chi HTTP Router"]
        MW["Middleware Pipeline<br/>CORS · JWT Auth · RBAC · Tenant Isolation · Idempotency"]
        Ctrl["Thin REST Controllers"]
    end

    subgraph Application["Application Layer (internal/pkg/*/command & query)"]
        Cmd["Command Handlers (Mutations)<br/>Originate · Disburse · Repay · Reverse · Restructure · WriteOff · EOD"]
        Qry["Query Handlers (Reads)<br/>Portfolio · Schedules · Statements · GL Entries · Audit Trail"]
    end

    subgraph Domain["Domain Layer (Pure Go · Zero Infra Imports)"]
        Agg["Aggregates<br/>CreditAccount · CreditProduct · Payment · CollectionCase · FundingSource"]
        SM["State Machines<br/>PENDING → ACTIVE → OVERDUE → DEFAULT → CLOSED / FROZEN / WRITTEN_OFF"]
        Calc["Financial Engines<br/>Amortization · FIFO Waterfall · Penalty Accrual · OJK 100% Cap"]
        GL["Double-Entry GL Engine<br/>Balanced Journals (Σ Debits = Σ Credits)"]
    end

    subgraph Infra["Infrastructure Layer (internal/app + repositories)"]
        Repo["PostgreSQL Repositories (sqlx)"]
        MQ["RabbitMQ Publisher & EOD Consumer"]
        WH["Webhook Dispatcher (Exponential Backoff)"]
    end

    Router --> MW --> Ctrl
    Ctrl --> Cmd
    Ctrl --> Qry
    Cmd --> Agg
    Agg --> SM
    Agg --> Calc
    Agg --> GL
    Cmd --> Repo
    Cmd --> MQ
    Cmd --> WH
    Qry --> Repo
```

### 3. Core Financial & Architectural Guarantees

| Capability | Implementation |
| :--- | :--- |
| **Exact Financial Precision** | All monetary columns use `DECIMAL(20,4)` in PostgreSQL and arbitrary-precision decimal arithmetic in Go (no floating-point drift). |
| **Immutable Double-Entry Ledger** | Every financial mutation (disbursement, repayment, fee, interest, penalty, write-off) writes balanced Debit/Credit journal lines (`Σ Debits === Σ Credits`). Corrections use compensating reversal entries—never destructive edits or soft deletes. |
| **Repayment Waterfall (FIFO)** | Configurable allocation priority (`PENALTY → FEE → INTEREST → PRINCIPAL`) across oldest unpaid schedules first, with deterministic partial-payment and overpayment handling. |
| **EOD Batch & OJK 100% Cap** | Asynchronous RabbitMQ-backed End-of-Day pipeline (`eod.process` + `eod.process.dlq`) updates Days Past Due (DPD), transitions account states, accrues progressive/flat penalties, and enforces the OJK 100% non-principal cost cap. |
| **Multi-Tenant & RBAC Security** | Strict `company_id` tenant scoping across queries/mutations, HS256 JWT authentication with PostgreSQL-backed token revocation (`revoked_tokens`), per-IP login rate limiting, and 4 roles (`ADMIN`, `OPS`, `RISK`, `AUDITOR`). |
| **Idempotency** | Mutating endpoints support `X-Idempotency-Key` to prevent duplicate disbursements or double-posted repayments on network retries. |

---

## Repository Structure

```text
lending-engine/
├── Caddyfile                   # Edge TLS reverse proxy config for crediq.id
├── docker-compose.yml          # Base multi-service stack (postgres, rabbitmq, core, ui)
├── docker-compose.prod.yml     # Production hardening overlay (internal-only DB/MQ + Caddy)
├── DEPLOYMENT.md               # Production deployment, env vars, backup & restore runbook
├── scripts/
│   ├── init-prod-env.py        # Cryptographically random production env generator
│   ├── smoke-test.sh           # End-to-end API & auth smoke test suite
│   └── backup-postgres.sh      # Automated gzipped PostgreSQL backup script
├── lending-engine-core/        # Go 1.26 Core Lending Engine (DDD/CQRS, PostgreSQL, RabbitMQ)
│   ├── api/                    # Middleware (JWT, RBAC, CORS, Tenant) & routes
│   ├── cmd/                    # HTTP server & worker entrypoints
│   ├── database/migrations/    # Versioned SQL migrations
│   ├── docs/                   # Deep-dive architecture, ERD, state machines & OpenAPI spec
│   └── internal/               # Domain aggregates, commands, queries, repositories, GL
└── lending-engine-ui/          # React + TypeScript + Tailwind Operations & Ledger Studio
    ├── nginx.conf              # Static SPA + reverse proxy (/api, /public, /health)
    └── src/                    # Workbench views, Time-Travel EOD simulator, API Inspector
```

---

## Architecture Deep-Dive Documentation

- **System & Production Topology**: [DEPLOYMENT.md](DEPLOYMENT.md)
- **Domain-Driven Design Layout**: [lending-engine-core/docs/architecture/ddd-layout.md](lending-engine-core/docs/architecture/ddd-layout.md)
- **Business Logic & Financial Rules**: [lending-engine-core/docs/architecture/business-rules.md](lending-engine-core/docs/architecture/business-rules.md)
- **Database Schema & ERD**: [lending-engine-core/docs/architecture/erd.md](lending-engine-core/docs/architecture/erd.md)
- **Account & Disbursement State Machines**: [lending-engine-core/docs/architecture/state-machines.md](lending-engine-core/docs/architecture/state-machines.md)
- **Double-Entry GL Mapping**: [lending-engine-core/docs/guides/gl-mapping.md](lending-engine-core/docs/guides/gl-mapping.md)
- **OpenAPI v1 Reference**: [lending-engine-core/docs/api-reference/index.md](lending-engine-core/docs/api-reference/index.md)

---

## Quick Start

### Local Development (Docker Compose)
```bash
docker compose up -d --build
./scripts/smoke-test.sh
```
Open `http://localhost:5175` (UI + API proxy) or `http://localhost:8080/health` (Core Engine).

### Production (`https://crediq.id`)
```bash
python3 scripts/init-prod-env.py
docker compose --env-file prod.env -f docker-compose.yml -f docker-compose.prod.yml up -d --build
```
See [DEPLOYMENT.md](DEPLOYMENT.md) for full environment variables, RBAC roles, and automated backup instructions.
