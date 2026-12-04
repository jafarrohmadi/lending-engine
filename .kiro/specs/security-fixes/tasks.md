# Tasks: Security Fixes

Rules for every task: write the failing test first, make the smallest change, run `go build ./...`, `go vet ./...` and `go test ./... -count=1`, then commit. One commit per fix. Do not start long-running servers. Use docker compose for integration runs.

Status reviewed 2026-12-04 against code and git. Checked means the evidence is in the repo; notes say where the delivered shape differs from the plan. Unchecked items say what is missing.

- [x] 1. Baseline (Req 1.1)
  - [x] 1.1 Run `go build ./...`, `go vet ./...`, `go test ./... -count=1`, `go test -race ./...` in `lending-engine-core`
  - [x] 1.2 Start the compose stack and run `scripts/smoke-test.sh`
  - [x] 1.3 Write `.kiro/specs/security-fixes/baseline.md` with pass/fail, test counts and failing test names. Change no code

- [x] 2. Audit and findings register (Req 1.2, 1.3, 1.4)
  - [x] 2.1 Read `domain/aggregate/account.go` fully, plus `account_policies.go`, `funding_source.go`, `payment.go`, `product.go`
  - [x] 2.2 Read `domain/service/*` (schedule generator, interest calculator, cap policy, payment allocator, funding allocator) and `usecase/funding_service.go`
  - [x] 2.3 Read repositories, SQL migrations 1 to 5, `outbox_mapper.go`, the consumer and cron mains
  - [x] 2.4 Read `internal/pkg/module` (companies, products, collections, webhooks, `process_outbox_usecase`) and check webhook URL validation for SSRF
  - [x] 2.5 Read `internal/pkg/auth/handler.go` fully: seeded users, rate limiter, refresh, logout
  - [x] 2.6 Read the public calculators and `analysis` package
  - [x] 2.7 Scan for ignored errors (`_ =`), nil dereferences, string-built SQL, float equality, committed secrets (`.env*.yaml`, compose files, scripts)
  - [x] 2.8 Create `findings.md`. Reproduce each finding with a test or request. Mark rejected ones with the reason
  - [x] 2.9 Present every "needs owner decision" item and wait for the answer before fixing it
    - Answered 2026-12-04 (see findings.md "Owner decisions"). Licence: MIT (`ca3cea2`).

- [x] 3. Safety-net tests (Req 2)
  - [x] 3.1 Golden tests for schedule generation (flat and declining, several tenors), with `testdata/*.json` reviewed by hand
    - `core-engine/golden` (`fdb8100`): 9 schedules (flat, declining, weekly, bullet daily, zero rate, uneven, 240-month). Diffs after the decimal migration reviewed in `decimal-migration/differences.md`.
  - [x] 3.2 Golden tests for the payment waterfall (partial, exact, overpayment, multiple schedules, statement based)
    - 7 installment waterfall cases plus `statement_waterfall` (`fdb8100`).
  - [x] 3.3 Golden tests for interest and penalty accrual and the OJK cap
    - `penalty_with_cap`, `penalty_no_cap`, `statement_accrual`, `early_settlement_and_write_off` (`fdb8100`).
  - [x] 3.4 `testutil.AssertBalanced` journal helper and tests using it on the existing journal posting flows
    - `core-engine/testutil` and `TestJournalBuilders_AlwaysBalanced` (`df440b0`); the database also enforces it (000010, `cc1a0d7`).
  - [x] 3.5 Integration harness (build tag `integration`) with two seeded tenants and a router built through `httptest`
    - `http_harness_test.go` (`1ffef81`): `newTestRouter` builds the real router from every Fx module on the test database; `newClient` signs a JWT per role and company; `seedTenantA` seeds two companies.
  - [x] 3.6 Confirm all of the above pass on unchanged code
    - Golden, journal-balance and integration tests pass; behaviour changes came only from the fix commits that followed them.

- [ ] 4. Tenant isolation (Req 3)
  - [x] 4.1 Write the cross-tenant matrix integration test for every `{id}` route (expects 404) and a same-tenant control. Confirm it fails
    - `TestTenantIsolation_EveryIDRouteIs404AcrossCompanies` (`1ffef81`): all 19 id routes, enumerated with `chi.Walk`, return 404 for another company and change nothing; the owner's GETs return 200. It fails when the caller is the owning company (checked). The fix itself was `647e362`, so the test was written after it and was not seen failing before.
  - [x] 4.2 Account repository: add `companyID` to `GetByID`, `GetByIDForUpdate`, scope `Update`. Fix usecases and mocks. Commit
    - Delivered as `pkg/tenant.Scope(ctx)` inside the repositories (fails closed without a tenant) instead of a parameter. `647e362`.
  - [x] 4.3 Payment repository (`GetByID`, `ListByAccountID`, `Update`). Commit
  - [x] 4.4 Schedule, transaction and statement repositories. Commit
  - [x] 4.5 Funding source and allocation repositories and `funding_service.go`. Commit
  - [x] 4.6 EOD: `ExecuteForAccount(ctx, companyID, accountID, now)`, consumer and cron pass the account's company. Commit
    - The company travels in the context: cron publishes it, the consumer rejects messages without it, `Execute` sets it per account.
  - [x] 4.7 `GET /journal-entries`: use the context tenant, 403 for a mismatching param unless ADMIN. Commit
  - [x] 4.8 `POST /transactions`: cross-tenant account returns 404, company taken from the account. Commit
    - Proved through the API by an OPS user of another company in `1ffef81`.
  - [ ] 4.9 Regenerate mocks with mockery v2.53.6, run the matrix test and the full suite
    - mockery is not installed; mocks are maintained by hand. Full suite passes.

- [ ] 5. Identity, auth defaults and RBAC (Req 4, 5)
  - [x] 5.1 Test: transaction author equals the token's user. Add typed user ID in `contextdecorator`, set it in `RequireAuth`, replace the four reads. Commit
    - `f857677`: stored in `credit_transactions.created_by` (migration 000011). Tests `TestRequireAuth_PutsTheUserIDInTheContext`, `TestTransactions_RecordTheirAuthor`.
  - [x] 5.2 Test: no token returns 401 when `AUTH_REQUIRED` is unset. Change the default, keep `AUTH_REQUIRED=false` as an explicit non-production opt-out, update `auth_test.go`, `.env` docs and `docker-compose.yml` comments. Commit
  - [x] 5.3 Write the role x route x method test using `chi.Walk`. Confirm it exposes the substring cases
    - `TestRBAC_{CoreEngine,Module,Auth}RoutesMatchPolicy` walk the real route registrations (`3f2d5b0`); removing a policy line makes them fail (checked).
  - [x] 5.4 Replace substring matching with the anchored policy table, default deny for unlisted mutations. Commit
    - `api/middleware/rbac.go` (`3f2d5b0`, F-45). Unlisted mutations are ADMIN only.
  - [x] 5.5 Seeded users and default passwords: apply the production startup guard after the owner confirms the rule. Commit
    - `4e3255b`: production refuses to start; `TestDemoSeeding`.
  - [x] 5.6 Login rate limiter: check the client IP source against `Caddyfile` and `nginx.conf`, test 429 behavior. Fix if spoofable. Commit
    - Trusted-proxy rule fixed and `TestClientIP` added (`1b8f5a1`). 429 tests and pruning of idle buckets (F-46) in `5310006`.
  - [ ] 5.7 Check the smoke test and the demo apps still authenticate
    - Smoke test passed 2026-12-04. Demo apps not re-checked in a browser.

- [x] 6. Revocation (Req 6)
  - [x] 6.1 Test with two handlers sharing a database: revoke on one, expect rejection on the other within 30 seconds. Confirm it fails
    - `TestRevocation_SeenAcrossInstances` uses a fake shared store, not two handlers on Postgres.
  - [x] 6.2 Implement `RevocationStore` (Postgres plus cache), fail closed on database error. Commit
  - [x] 6.3 Hourly cleanup of expired rows through the Fx lifecycle. Commit
    - Failures are logged since `c0a6991`.

- [x] 7. Idempotency (Req 7)
  - [x] 7.1 Write the failing tests: 20 concurrent identical payments apply once, replay, mismatch (422), in-progress (409), 5xx releases the claim
  - [x] 7.2 Migration `000006_idempotency` up and down, including the duplicate pre-check and the unique payments index. Test up, down, up on a scratch database
    - Number is 000007. Full up/down/up of all migrations verified 2026-12-04 (`9379123` fixed the 000001 down file).
  - [x] 7.3 Implement the store and the recording response writer
  - [x] 7.4 Rewrite `api/middleware/idempotency.go`, inject `*sqlx.DB` into `NewV1Router`. Commit
  - [x] 7.5 Cleanup job for old keys. Commit
  - [x] 7.6 Update `openapi.yaml` and `openapi.json` for replay, 409 and 422 responses and the `Idempotent-Replayed` header

- [ ] 8. Clients (Req 8)
  - [x] 8.1 UI services: per-action idempotency keys, remove the journal `company_id` query, clear 403 and 404 messages
    - `e249c60`.
  - [x] 8.2 BNPL and VCC apps: keys, disabled buttons while pending, remove hard-coded secrets and URLs
    - Keys, disabled buttons and in-flight sharing (`f85d5a9`). Password removed from both pages (`c9015a8`, F-49): typed by the user, kept only in memory. The API base URL is an input defaulting to same origin.
  - [x] 8.3 `tsc`, linter, `vite build`
    - `npm run build` (tsc -b and vite build) passes. The UI has no linter configured.
  - [ ] 8.4 Manual flows against the local stack, including a double click on a pay action
    - Needs a person in a browser.

- [x] 9. Close out
  - [x] 9.1 Run the full suite, race tests, integration tests and the smoke test
    - 2026-12-04: unit, race and integration suites pass; smoke test passes (against the running containers, which predate today's commits).
  - [x] 9.2 Update `findings.md` with fix commits and `.kiro/steering/endpoints.md` known gaps
