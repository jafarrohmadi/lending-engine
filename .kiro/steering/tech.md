# Tech

## Backend: `lending-engine-core`
- Go (module `github.com/crediq/core`, go 1.26.x), Chi router, Uber FX DI, sqlx + PostgreSQL 16, RabbitMQ 3.13 (`eod.process` and DLQ).
- DDD + CQRS: command and query handlers, thin controllers, pure domain.
- Config: `.env.yaml` (local) and `.env.docker.yaml` (docker). Do not commit real secrets.
- Migrations: `database/migrations/NNNNNN_name.{up,down}.sql`. Add new numbered pairs, never edit applied ones.
- Auth: HS256 JWT, revoked tokens in Postgres, per-IP login rate limit.
- Docs and OpenAPI: `docs/api-reference/openapi.yaml` and `.json`. Update both when changing endpoints.

## Frontend: `lending-engine-ui`
- React, TypeScript, Vite, Tailwind. Served by Nginx, which proxies `/api`, `/public`, `/health` to core.
- UI gates actions by role (ADMIN, OPS, RISK, AUDITOR).

## Infra
- `docker-compose.yml` (base) and `docker-compose.prod.yml` (prod overlay, internal-only DB and MQ). Caddy handles TLS for crediq.id.
- Scripts: `scripts/init-prod-env.py`, `scripts/smoke-test.sh`, `scripts/backup-postgres.sh`.

## Deploy (do it after every pushed change)
- Owner's standing request: once a change is committed, tested and pushed, deploy it to crediq.id with `DEPLOY_KEY=~/Downloads/crediq.pem ./scripts/deploy.sh <services>` (`ui` for console/nginx, `core ui` for backend; `apps/` needs no rebuild). Then check the live site.
- The server is not a git checkout. Never overwrite its `prod.env` or `Caddyfile` (it also proxies other sites), and never touch the other containers on the host (karivio, tanding).
- Cloudflare sits in front; HTML is `no-cache`, hashed assets are immutable (F-55).

## Commands
- Run stack: `docker compose up -d --build`, then `./scripts/smoke-test.sh`.
- Go tests: `go test ./... -count=1` from `lending-engine-core`.
- Entrypoints are `cmd/http`, `cmd/consumer`, `cmd/cron`.
- Integration tests: `TEST_DB_ADMIN_DSN=postgres://... go test -tags integration ./internal/integration/...` (creates and drops its own databases).
- Tests: ~71 `_test.go` files, mostly usecase, domain and controller tests using mocks in `repository/mocks`.
- Do not run dev servers or watchers from the agent. Ask the user to run them.

## Known inconsistencies
- `implementation_plan.md` (domain events and transactional outbox refactor) is largely implemented: `domain/base/aggregate_root.go`, `domain/event/*`, `application/integration/outbox_mapper.go`, `repository/outbox_event.go`, `worker/outbox_relay.go`. Its Windows file paths are stale.
- `pkg/redis` and a Redis target in the Makefile exist, but Redis is not in the documented stack.
- Money arithmetic in Go is exact decimal (see product.md). The UI simulator works in whole rupiah with exact rate products (`lending-engine-ui/src/utils/money.ts`); it is browser-only and its rules differ from the engine (cap includes fees, penalty on principal and interest).
- Every outbox event goes through the mapper (`STATEMENT_ISSUED` and `ACCOUNT_DRAWDOWN_AUTHORIZED` converted in `b0f6049`).
- The outbox relay publishes to topic exchange `outbox.events` every 2s (batch 50, `FetchPending` with SKIP LOCKED), routing key `<aggregate_type>.<event_type>`. Rows are claimed atomically; a failed publish backs off 30s, 1m, 2m ... up to 1h and stops after 10 tries (delivery state lives in `broker_*` columns, separate from `status`, which the webhook sender owns).
