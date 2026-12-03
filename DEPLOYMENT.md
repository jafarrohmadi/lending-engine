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
| `DEMO_USER_PASS` | `lending123` | Override default demo credential when `SEED_DEMO_USERS=true` |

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
