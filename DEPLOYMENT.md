# Lending Engine — Deployment & Production Runbook

## Architecture

```
Browser (HTTPS)
   └── Edge TLS Proxy / Load Balancer
          └── ui (Nginx 1.27 Alpine · Port 5175 -> 80)
                 ├── Static SPA (/assets/* immutable cache + gzip + security headers)
                 └── Reverse Proxy (/api/*, /public/*, /health)
                        └── core (Go 1.26 · lending-engine-core · Port 8080)
                               ├── PostgreSQL 16 (SQL migrations tracked in schema_migrations_applied)
                               └── RabbitMQ 3.13 (eod.process + eod.process.dlq)
```

---

## Required Environment Variables

Create a `.env` file in `/lending-engine` (or inject via your secret manager in production):

| Variable | Dev / Staging Example | Production Requirement |
| :--- | :--- | :--- |
| `APP_ENV` | `development` | `production` (disables demo user seed & requires strict CORS + JWT key) |
| `AUTH_REQUIRED` | `true` | `true` |
| `JWT_SIGNING_KEY` | `dev-local-key` | 64+ char cryptographically random secret |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:5175` | Exact production domain(s), comma-separated (e.g. `https://ops.yourdomain.com`) |
| `DB_USER` | `postgres` | Least-privilege PostgreSQL user |
| `DB_PASSWORD` / `PGPASSWORD` / `POSTGRES_PASSWORD` | `postgres` | Strong secret from secret manager |
| `DB_NAME` | `crediq` | Production database name |
| `DB_SSLMODE` | `disable` | `require` or `verify-full` |
| `RABBITMQ_USER` / `RABBITMQ_PASS` | `guest` / `guest` | Dedicated RabbitMQ credentials |
| `RABBITMQ_URL` | `amqp://guest:<REDACTED_DB_PASSWORD>@rabbitmq:5672/` | Authenticated AMQP/AMQPS URL |

---

## 1. Staging / Local Docker Startup & Verification

```bash
cd /Users/amartekadmin/Project/lending-engine
docker compose up -d --build
docker compose ps
./scripts/smoke-test.sh
```

- **UI Console**: `http://localhost:5175`
- **Core Health**: `http://localhost:8080/health`
- **RabbitMQ Management**: `http://localhost:15672`

### Demo Accounts (Non-Production Only)
Password=<REDACTED_PASSWORD> `lending123` (override with `DEMO_USER_PASS`):
- `<REDACTED_EMAIL>` (`ADMIN`) — Full access + user registration (`POST /api/v1/auth/register`)
- `<REDACTED_EMAIL>` (`OPS`) — Origination, disbursement, payments, transactions, EOD
- `<REDACTED_EMAIL>` (`RISK`) — Read, freeze/unfreeze, write-off, restructure, collections
- `<REDACTED_EMAIL>` (`AUDITOR`) — Read-only (`GET` only; mutations return `403 Forbidden`)

---

## 2. Production Deployment

```bash
cd /Users/amartekadmin/Project/lending-engine
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build
```

Production overlay (`docker-compose.prod.yml`) enforces:
- `APP_ENV=production`, `AUTH_REQUIRED=true`, `DB_SSLMODE=require`
- Mandatory `JWT_SIGNING_KEY` and `CORS_ALLOWED_ORIGINS`
- Internal-only `postgres` & `rabbitmq` (no host port exposure)
- CPU/Memory resource limits + JSON log rotation

---

## 3. PostgreSQL Backup & Restore

### Automated Daily Backup (Cron)
```bash
# Run daily at 02:00 WIB (retains 14 days by default)
0 2 * * * cd /path/to/lending-engine && ./scripts/backup-postgres.sh >> /var/log/lending-backup.log 2>&1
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
