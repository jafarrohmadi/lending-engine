# Baseline (security-fixes task 1)

Date: 2026-12-04. Branch HEAD: f7b3a0c. No code was changed. Untracked: `.kiro/` only.
Toolchain: go1.26.5 darwin/arm64, Docker 29.6.2.

| Check | Result |
|---|---|
| `go build ./...` | pass |
| `go vet ./...` | pass, no output |
| `go test ./... -count=1` | pass. 152 `Test*` functions in 71 test files. 10 packages have tests: api/middleware, docs, analysis, controller, domain/aggregate, domain/service, usecase, module/controller, module/usecase. All other packages have no tests (repositories, auth handler, worker, consumer, cron, outbox mapper, entities, public routes wiring). |
| `go test -race ./... -count=1` | pass |
| `docker compose up -d --build` | pass after remapping ports (see below). core, postgres, rabbitmq healthy, ui up |
| `scripts/smoke-test.sh` | **FAIL at step 5** |

## Smoke test detail
Steps 1 to 4 pass (health, 401 without token, 403 for AUDITOR write, ADMIN login). Step 5 passes for `/auth/me`, `/products`, `/credit-accounts` and fails for `GET /api/v1/journal-entries`: returns 400 instead of 200.

Cause (read from `journal_controller.go`): the controller requires a `company_id` query parameter and returns 400 without it. The script sends the company in `X-Company-Id` only. The script and the endpoint contradict each other, so the smoke test has been failing against the current code. Step 5 stops at the first failure, so `/collections` was not checked.
This is tied to security-fixes requirement 3.3 (journal endpoint must use the tenant from context). Fixing that requirement also makes the smoke test pass. Do not "fix" the script by adding the query parameter.

## Environment notes
- Ports 8080 and 5432 on this machine were already in use by other processes, so the baseline stack ran with `CORE_PORT=18080` and `DB_PORT=15432`, project name `lending-baseline`, env file `/tmp/baseline.env` (random password, outside the repo). The smoke test used the UI port 5175 and was not affected.
- The compose file needs `POSTGRES_PASSWORD`, `DB_PASSWORD`, `PGPASSWORD` and `RABBITMQ_URL` set, or it warns and starts with blanks. This is not described in the root README quick start.
- The demo users logged in with the default password `lending123` (fallback in `auth/handler.go` `seedDefaultUsers` when `DEMO_USER_PASS` is unset), with `APP_ENV=development`. Whether seeding also happens in production is an audit item.

## Not measured
- Test coverage percentage.
- Integration behavior beyond the smoke test (no end-to-end money flows run yet).

## Re-run commands
```
cd lending-engine-core && go build ./... && go vet ./... && go test ./... -count=1 && go test -race ./... -count=1
docker compose -p lending-baseline --env-file /tmp/baseline.env up -d
./scripts/smoke-test.sh
docker compose -p lending-baseline --env-file /tmp/baseline.env stop
```
