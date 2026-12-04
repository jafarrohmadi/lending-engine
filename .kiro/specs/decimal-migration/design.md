# Design: Decimal Money Migration

Read with `requirements.md`. Depends on the golden tests from `security-fixes` task 3. Paths are under `lending-engine-core/` unless noted.

## What the code does today (verified)
- Aggregates and entities hold money as strings (`CreditLimit`, `DuePrincipal`, and so on), stored as `DECIMAL(20,4)`.
- `pkg/util/decimal` has `ParseDecimal(string) float64` (returns 0 on empty or invalid input) and `FormatDecimal(float64) string` (4 decimal places).
- `account.go` has 19 `float64` references and uses `strconv.ParseFloat` and `FormatFloat` in places. Usecases (record payment, reversal, early settlement, EOD, drawdown) also parse and sum with `float64`. Some format at 2 decimal places (`'f', 2`) for event fields and 4 elsewhere.
- Drawdown request bodies use `float64` JSON fields.
- `ParseDecimal` hides invalid input as zero.

## Decisions
- Library: `github.com/shopspring/decimal`, behind `pkg/util/decimal`. No other package imports it directly except through the wrapper, enforced by the guard test.
- Rounding [NEEDS OWNER DECISION, proposed]: half-up (away from zero) at 4 decimal places for stored values. Display and event fields round to the currency's minor unit. Currency precision is confirmed in the audit (IDR uses 0 or 2 places in practice). Intermediate results keep more precision (16 places) and are rounded only when stored, allocated or compared with a limit.
- Divisions use `DivRound` with explicit precision. Powers for annuity payments use integer exponents with an explicit precision parameter (`PowWithPrecision`), after checking the version of the library supports it.
- Remainders: wherever an amount is split (schedule principal, funding allocation, waterfall), the last element receives the rounding remainder so the parts sum exactly.

## Wrapper API (`pkg/util/decimal`)
```go
type Money = decimal.Decimal
func Parse(s string) (Money, error)        // error on invalid; empty string is an error unless ParseOrZero is used
func ParseOrZero(s string) Money           // for fields that are legitimately empty
func MustParse(s string) Money             // tests only
func Zero() Money
func FromInt(i int64) Money
func Format(m Money) string                // 4 decimal places, stored form
func FormatScale(m Money, places int32) string
func Round4(m Money) Money
func Min(a, b Money) Money; func Max(a, b Money) Money
func Allocate(total Money, weights []Money) []Money  // parts sum exactly to total
```
- `ParseDecimal` and `FormatDecimal` stay as deprecated adapters until the last caller is gone, then are deleted.
- `Parse` errors surface as validation errors at the API boundary and as hard errors inside usecases. The old silent-zero behavior is the source of hidden bugs, so each call site is classified as "must be valid" or "may be empty".

## Conversion order (bottom up)
Each step: run the golden suite before and after, review every difference by hand, record it as "correction" or "regression", fix regressions.
1. Wrapper and unit tests (including the 0.1 + 0.2 and rounding cases).
2. `domain/service`: `cap_policy`, `interest_calculator`, `schedule_generator`, `payment_allocator`, `funding_allocator`. Pure functions, easiest to test.
3. `domain/entity` helpers (schedule and statement amounts).
4. `domain/aggregate/account.go`: convert method by method. The file is about 1,770 lines, so work in groups: disbursement, installment payment, statement payment, overpayment, interest and penalty accrual, late detection and due amounts, restructure, early settlement quote and execution, drawdown, reversal.
5. Usecases: record payment, reversal, early settlement, EOD, drawdown, funding service.
6. Request and response types and controllers: drawdown amounts accept a JSON number or string during a transition window through a custom type `decimal.JSONAmount` (unmarshals both, marshals as string). Responses are strings. The transition is documented and the number form is removed in a later release.
7. Public calculators and the `analysis` package: decide per function whether it is financial. Financial results (installments, totals) use decimal. Statistical or simulation math that is not money may stay float, listed in the guard allowlist with a reason.
8. Remove the deprecated adapters.

## Guard test
- `internal/pkg/core-engine/guard/float_guard_test.go` parses Go files in `domain/`, `usecase/` and `repository/` with `go/parser` and fails on any identifier `float64` or `float32`, or calls to `strconv.ParseFloat`, `strconv.FormatFloat`, except entries in `allowlist.txt` (file, function, reason).
- Same test fails when any file other than the wrapper imports `shopspring/decimal`.

## Tests
- Property tests (`testing/quick` or table-driven randomized with fixed seeds): allocations sum to the payment; schedule principal parts sum to the principal; no balance becomes negative; round trip `Parse(Format(x)) == x`; OJK cap never exceeded.
- Golden suite from `security-fixes` as the regression net.
- Known examples: `0.1 + 0.2 == 0.3`; a 1,000-installment schedule sums to the cent; a payment of `0.0001` is handled at the scale boundary.

## Docs, build files and final regression (Requirement 5)
- `Makefile`: `build` and `run` use `./cmd/http`. Remove the Redis target and the stale comment. Check whether `pkg/redis` is used at all. If not, record it as dead code, delete only on owner approval.
- Core `Readme.md`: quick start uses Postgres, `.env.yaml` or `.env.docker.yaml`, `docker compose`, and the real commands. Remove the MySQL migrate line and the `cmd/server` command.
- Migrations: add `000004_create_users_auth_table.down.sql` and `000005_create_revoked_tokens_table.down.sql`. Test up, down, up.
- Licence [NEEDS OWNER DECISION]: root README says MIT, core README says BUSL 1.1, and the badge links to `LICENSE`. Read `LICENSE`, then ask the owner which applies. No legal text is changed without the answer.
- OpenAPI: money fields become `type: string` with a decimal pattern. Update `openapi.yaml` and `openapi.json` together.
- `.kiro/steering/product.md`, `tech.md` and `endpoints.md` are updated to remove the float64 notes.
- Final report: a table of finding, fix commit, test and deferred items with reasons.

## Risks
- Numeric results will differ from today's in rounding edge cases. Every difference is reviewed. A change that the owner does not accept is reverted or the rounding rule is adjusted.
- `account.go` is large, so partial conversions leave mixed code. Mitigation: convert in small commits, keep the build and golden suite green at every commit, and keep adapters until the end.
- Clients that send numeric JSON for drawdowns keep working through the transition type.
