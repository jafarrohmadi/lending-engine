# Lending Engine — Deployment & Production Runbook

Live Production: **https://crediq.id**

---

## Production Architecture

```mermaid
flowchart TB
    Browser["Browser / API Client (HTTPS)"]
    Caddy["Caddy 2.8 Edge Reverse Proxy<br/>Auto TLS (Let's Encrypt) · HTTP/2 & HTTP/3<br/>crediq.id (80/443)"]
    UI["lending-engine-ui<br/>Nginx 1.27 Alpine (Internal :80)<br/>Static SPA + Gzip + Security Headers"]
    Core["lending-engine-core<br/>Go 1.26 · Chi + Uber FX (Internal :8080)<br/>DDD/CQRS · JWT + RBAC · Double-Entry GL"]
    PG[("PostgreSQL 16 Alpine<br/>Internal lending-net :5432<br/>DECIMAL(20,4) Ledger + Migrations")]
    RMQ[["RabbitMQ 3.13 Alpine<br/>Internal lending-net :5672<br/>eod.process + eod.process.dlq"]]

    Browser --> Caddy
    Caddy --> UI
    UI -->|"/api/* · /public/* · /health"| Core
    Core --> PG
    Core --> RMQ
```

### Network & Security Boundaries
- **Public surface**: Only Caddy (`80/tcp`, `443/tcp`, `443/udp`) is bound to host ports. `postgres`, `rabbitmq`, `core`, and `ui` have zero public host port bindings in `docker-compose.prod.yml`.
- **Internal Docker network (`lending-net`)**: All service-to-service traffic (`ui -> core -> postgres / rabbitmq`) stays strictly inside an isolated bridge network.
- **TLS & Canonical Host**: `http://crediq.id`, `http://www.crediq.id`, and `https://www.crediq.id` permanently redirect (`301`) to `https://crediq.id` with HSTS enabled.
- **Database Migrations**: Executed automatically on container startup via `docker-entrypoint.sh` and tracked idempotently in `schema_migrations_applied`.

---

## Required Environment Variables

Generate production credentials automatically with `python3 scripts/init-prod-env.py` (writes `prod.env` with `chmod 600`), or inject via your secret manager:

| Variable | Local Dev Default | Production Requirement |
| :--- | :--- | :--- |
| `APP_ENV` | `development` | `production` (enforces strict CORS & mandatory JWT signing key) |
| `AUTH_REQUIRED` | `true` | `true` |
| `JWT_SIGNING_KEY` | `lending-engine-dev-signing-key` | 64-char cryptographically random hex secret |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:5175` | `https://crediq.id,https://www.crediq.id` |
| `DB_USER` | `postgres` | PostgreSQL user |
| `DB_PASSWORD` / `PGPASSWORD` / `POSTGRES_PASSWORD` | `postgres` | Strong random secret (20+ bytes hex) |
| `DB_NAME` | `crediq` | `crediq` |
| `DB_SSLMODE` | `disable` | `disable` for internal Docker bridge; `require` / `verify-full` for external managed DB |
| `RABBITMQ_USER` / `RABBITMQ_PASS` | `guest` / `guest` | Dedicated RabbitMQ user & random secret |
| `RABBITMQ_URL` | Internal AMQP URI (`rabbitmq:5672`) | Authenticated AMQP/AMQPS URI using `RABBITMQ_USER` & `RABBITMQ_PASS` |
| `SEED_DEMO_USERS` | `true` (non-prod) | `false` by default in prod; set `true` only if demo accounts are desired |
| `DEMO_USER_PASS` | `lending123` | Required secret when `SEED_DEMO_USERS=true`; the core refuses to start in production if it is unset or `lending123` (`scripts/init-prod-env.py` generates one) |

---

## 1. Local / Staging Docker Startup & Verification

```bash
cd lending-engine
docker compose up -d --build
docker compose ps
./scripts/smoke-test.sh
```

- **UI Console**: `http://localhost:5175`
- **Core Health**: `http://localhost:8080/health`
- **RabbitMQ Management**: `http://localhost:15672`

### Seeded Operator Roles (when `SEED_DEMO_USERS=true` or non-production)
All seeded accounts belong to domain `crediq.id` with default passphrase `lending123` (override via `DEMO_USER_PASS`):
- Handle `admin` (`ADMIN`) — Full access + user registration (`POST /api/v1/auth/register`)
- Handle `ops` (`OPS`) — Origination, disbursement, payments, transactions, EOD
- Handle `risk` (`RISK`) — Read, freeze/unfreeze, write-off, restructure, collections
- Handle `auditor` (`AUDITOR`) — Read-only (`GET` only; mutations return `403 Forbidden`)

---

## 2. Production Deployment (`crediq.id`)

```bash
cd /home/ubuntu/lending-engine
python3 scripts/init-prod-env.py
docker compose --env-file prod.env -f docker-compose.yml -f docker-compose.prod.yml up -d --build
```

### Routine deploys from a workstation
After a change is committed and pushed, ship it with `scripts/deploy.sh` and the services it touches:

```bash
DEPLOY_KEY=~/Downloads/crediq.pem ./scripts/deploy.sh ui        # console or nginx changes
DEPLOY_KEY=~/Downloads/crediq.pem ./scripts/deploy.sh core ui   # backend changes (backs up the DB first)
```

The script refuses uncommitted or unpushed work, ships only tracked files (`git archive`), never overwrites `prod.env` or the server's `Caddyfile`, deletes nothing, records the revision in `DEPLOYED_REVISION`, and waits for `/health`. The demo apps in `apps/` are a bind mount and update without a rebuild.

Production overlay (`docker-compose.prod.yml`) enforces:
- `APP_ENV=production`, `AUTH_REQUIRED=true`
- Mandatory `JWT_SIGNING_KEY` and strict `CORS_ALLOWED_ORIGINS`
- Internal-only `postgres`, `rabbitmq`, `core`, and `ui` (no direct public ports)
- Caddy edge proxy (`Caddyfile`) with automatic HTTPS certificates
- CPU/Memory resource limits + JSON log rotation (`json-file`, max 10m–20m)

---

## 3. PostgreSQL Backup & Restore

### Automated Daily Backup (Cron)
```bash
# Run daily at 02:00 WIB (retains 14 days by default)
0 2 * * * cd /home/ubuntu/lending-engine && ./scripts/backup-postgres.sh >> /var/log/lending-backup.log 2>&1
```

### Restore from Backup
```bash
gunzip -c ./backups/postgres/crediq_YYYYMMDD_HHMMSS.sql.gz | \
  docker exec -i lending-engine-postgres psql -U postgres -d crediq
```

---

## 4. Auth & RBAC Endpoints

| Endpoint | Auth | Purpose |
| :--- | :--- | :--- |
| `POST /api/v1/auth/login` | Public (10 req/min/IP rate-limited) | Verify bcrypt credentials & issue 24h HS256 JWT |
| `GET /api/v1/auth/me` | Bearer JWT | Return current authenticated user claims |
| `POST /api/v1/auth/refresh` | Bearer JWT | Issue fresh 24h JWT |
| `POST /api/v1/auth/logout` | Bearer JWT | Revoke JWT in memory & PostgreSQL `revoked_tokens` |
| `POST /api/v1/auth/register` | Bearer JWT (`ADMIN` only) | Create new operator user in PostgreSQL |

---

## Changes in the bug-fix pass (read before upgrading)

New migrations run automatically on start (`000006` to `000008`). Back up the database first (`scripts/backup-postgres.sh`).

| Variable | Default | Meaning |
| :--- | :--- | :--- |
| `AUTH_REQUIRED` | required | Authentication is on unless set to `false`. `false` is ignored when `APP_ENV=production`. Clients that call the API without a token and relied on the old open default now get `401`. |
| `WEBHOOK_ALLOW_PRIVATE_TARGETS` | off | `true` lets webhooks target private or loopback addresses, for local development. Ignored in production. Webhook URLs that resolve to internal addresses are otherwise refused (`422`). |
| `TRUSTED_PROXY_CIDRS` | private ranges | Extra proxy networks whose `X-Real-IP` is believed by the login rate limiter. |

Things that behave differently after the upgrade:

- **Idempotency is enforced.** A repeated `X-Idempotency-Key` returns the first response instead of running again. Migration `000007` creates the key table. It also tries to add a unique index on `payments (company_id, idempotency_key)`; if existing payments already repeat a key it prints a warning, skips the index and deletes nothing. Review those payments with the query in the warning.
- **Card drawdowns must be authorized first.** Migration `000006` creates `credit_drawdowns`. Holds authorized before the upgrade have no row and cannot be settled; authorize them again and clear stale `credit_accounts.reserved_amount`.
- **Principal balances.** Before the fix, `eod_balance_principal` was counted twice after the first EOD (and statement-account repayments twice). Existing accounts keep their stored balances. Compare each account's balance with `DISBURSEMENT` minus `REPAYMENT_PRINCIPAL` transactions before relying on interest figures, and correct by hand where they differ.
- **Webhooks and the message broker** now track delivery separately (`000008`). Events that were marked processed before the upgrade are treated as already published to the broker; their webhooks were never sent and are not re-sent.
- **Payments recorded before the upgrade cannot be reversed through the API** (their allocations were not linked to the payment). The call returns `422`.
- `GET /api/v1/journal-entries` uses the signed-in company. `company_id` in the query is accepted for ADMIN tokens only.
- Demo users: with `APP_ENV=production` and `SEED_DEMO_USERS=true`, the core **refuses to start** if `DEMO_USER_PASS` is unset or `lending123`. Set a secret value or turn seeding off. The demo apps (`apps/*/index.html`) ask for the OPS password on the page and keep it only in memory; no password is written in them. Use `DEMO_USER_PASS` of the deployment.
