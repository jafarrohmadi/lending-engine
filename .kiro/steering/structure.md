# Structure

```
lending-engine/
├── apps/{bnpl-checkout,vcc-corporate}/   static demo apps
├── lending-engine-core/
│   ├── api/{middleware,routes}/          auth, tenant, idempotency, audit, cors, logger, request_id
│   ├── cmd/{http,consumer,cron}/         entrypoints
│   ├── config/  database/migrations/  docs/
│   └── internal/
│       ├── app/  constant/  delivery/  helper/
│       └── pkg/{auth,core-engine,module}/
│           core-engine: domain, application, usecase, repository, controller, worker, analysis
├── lending-engine-ui/src/{components,engine,services,types,utils}
├── scripts/  Caddyfile  docker-compose*.yml  DEPLOYMENT.md
```

## Domain layer rules (`internal/pkg/core-engine/domain`)
- Packages: `aggregate`, `service`, `entity`, `valueobject`.
- Allowed imports: aggregate to service, entity, valueobject. service to entity, valueobject. entity to valueobject. valueobject imports no domain package.
- Domain never imports usecase, repository, delivery, postgres, rabbitmq, http, json or outbox code.
- Aggregates: CreditAccount, FundingSource, Payment, CreditProduct. State changes go through an aggregate root.
- CreditTransaction and JournalEntry are append-only.
- One file per value object type.
- `internal/pkg/module` has its own outbox and value objects. Do not import `core-engine/domain/entity` from it.

## Conventions
- Controllers stay thin. Logic lives in usecase and domain.
- New financial mutations must post a balanced journal entry (`journal_posting.go`).
- Architecture reference docs are in `lending-engine-core/docs/architecture/` and `docs/guides/`.

## Request and write flow (verified)
- Routes are registered in `internal/pkg/core-engine/init.go` (Fx module) under `/api/v1`, plus unauthenticated `/public/v1/{calculate,simulate-extra-payment,compare-tenors}`.
- A mutating usecase runs inside `txManager.ExecuteInTx(ctx, func(uow) error)`: load the account with `GetByIDForUpdate`, call aggregate methods (for example `ProcessInstallmentPayment`, `ProcessStatementPayment`, `ProcessOverpayment`, `CheckForClosure`), persist schedules, statements and transactions through `uow` repos, call `PostJournalEntryIfNeeded` per transaction, update the account, then `dispatchEvents`.
- `dispatchEvents` drains the aggregate's domain events, maps them with `integration.OutboxMapper`, and writes them to the outbox in the same transaction. A mapping failure rolls everything back.
- `worker/outbox_relay.go` publishes pending outbox rows to RabbitMQ.
- `domain/aggregate/journal_posting.go` (`BuildJournalEntryIfNeeded`) maps each transaction type to one debit and one credit line using per-account GL codes. It returns nil when `EnableJournalEntries` is false or a code is empty.
- `CreditAccount` (account.go, ~1770 lines) holds snapshotted product config, due and paid buckets (principal, interest, penalty, fee), DPD fields and GL codes. Money fields are strings.
- Commands live in `application/command`, read models in `application/view`.
- EOD: `cmd/cron` lists active accounts and publishes one RabbitMQ message per account (`company_id`, `account_id`, `eod_date`). `cmd/consumer` processes them with `CalculateEODUsecase.ExecuteForAccount`. `POST /eod/calculate` is also exposed.
- Besides `pkg/` at the module root there are shared helpers: config, database, rabbitmq (with DLQ), logger, response, rest, validator.
- `internal/pkg/core-engine/analysis` holds household-shock and assumption analysis used by the public calculation endpoints.

## GL and EOD facts (verified 2026-12-04)
- Penalty and fee income are cash basis (owner decision): no journal on accrual, income on repayment. `PenaltyBookingType` CHARITY is stored but not used when posting (open, owner).
- Reversal journals mirror each original component (`BuildReversalJournalEntry`).
- Overpayments post to portfolio (PRINCIPAL_REDUCTION) or `gl_advance_payment_code`; an excess beyond the principal owed is `OVERPAYMENT_ADVANCE`.
- `JournalRepository.Create` validates balance (`JournalEntry.Validate`); the database checks again at commit (000010).
- EOD `Execute` continues past failing accounts; `ExecuteForAccount` skips a business day earlier than the last processed one (`last_account_appraisal_date`).
- The consumer handler is `internal/delivery/consumer.HandleEODMessage`; failures go to `eod.process.dlq` with `x-failure-reason`.
- Ledger reconciliation formulas and full lifecycle tests are in `internal/integration/lifecycle_test.go`.

See `endpoints.md` for the per-endpoint map and the known gaps list.
