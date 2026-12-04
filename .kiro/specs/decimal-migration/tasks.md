# Tasks: Decimal Money Migration

Prerequisite: `security-fixes` task 3 (golden tests, journal balance helper) is done. Prefer to run after `ledger-and-eod`, so journal and reversal changes are not mixed with numeric changes.
Rules for every task: golden suite before and after, review each difference, one commit per component, build and tests green at every commit.

- [x] 1. Decisions and wrapper (Req 1)
  - [x] 1.1 Confirm the rounding rule with the owner (proposed half-up, 4 places stored) and each currency's display precision
    - Decided 2026-12-04: half-up, 4 decimals stored, IDR displayed without decimals. Scope: about 220 float64, 240 ParseFloat and 220 FormatFloat lines in non-test code.
  - [x] 1.2 Add `shopspring/decimal` to `go.mod`. Check the version supports `PowWithPrecision`
    - v1.6.0 (`a151753`); `PowWithPrecision` used by the annuity in `domain/service/amortization.go`.
  - [x] 1.3 Write failing unit tests for the wrapper: `0.1 + 0.2`, rounding at boundaries, `Parse` errors, `Format`, `Allocate` sums exactly
    - `pkg/util/decimal/money_test.go` (`a151753`).
  - [x] 1.4 Implement the wrapper. Keep `ParseDecimal` and `FormatDecimal` as deprecated adapters
    - `pkg/util/decimal/money.go` (`a151753`); adapters removed later in 9.1.
  - [x] 1.5 Inventory every `ParseDecimal`, `ParseFloat`, `FormatFloat` and `float64` use. Classify each as "must be valid" or "may be empty". Save the list in `.kiro/specs/decimal-migration/inventory.md`
    - `inventory.md`; the guard's `-list-uses` output was the source (529 uses in 104 functions).

- [x] 2. Guard test (Req 4.3)
  - [x] 2.1 Write `float_guard_test.go` with `allowlist.txt`. Seed the allowlist with every current use so it passes today
    - `guard/float_guard_test.go` (`0997cd3`). Also fails on direct shopspring imports outside the wrapper.
  - [x] 2.2 Each later task removes its entries from the allowlist. The test must fail if an allowlist entry no longer exists (no stale entries)
    - Stale-entry check in `0997cd3`; allowlist shrank from 104 functions to 21 (`e3e35b9`, `10527bb`).

- [x] 3. Domain services (Req 2)
  - [x] 3.1 `cap_policy` with golden and property tests
    - `e3e35b9`; `cap_policy_test.go`, OJK cap bound test. Fixed the "unlimited" headroom of 999,999,999.
  - [x] 3.2 `interest_calculator`
    - `e3e35b9`.
  - [x] 3.3 `schedule_generator` (flat and declining, annuity with `PowWithPrecision`). Test that principal parts sum to the principal and the last installment absorbs the remainder. Include a 1,000-installment case
    - `domain/service/amortization.go` and `amortization_property_test.go` (1,000-installment case, 1,500 random schedules) in `e3e35b9`.
  - [x] 3.4 `payment_allocator`. Property test: allocated parts sum to the payment, no negative balances
    - `TestAllocateComponents_Property` (`e3e35b9`).
  - [x] 3.5 `funding_allocator`. Property test: allocations sum exactly
    - `TestDistributeAmount_Property` (`e3e35b9`). Fixed: updated sources were counted twice.

- [x] 4. Aggregate (Req 2, 4)
  - [x] 4.1 Disbursement and schedule creation
  - [x] 4.2 Installment payment, overpayment and closure
  - [x] 4.3 Statement payment and billing statement generation
  - [x] 4.4 Interest and penalty accrual, late detection, due amounts, default and write-off checks
  - [x] 4.5 Restructure and reamortization
    - Fixed: LAST_INSTALLMENT used the annual rate per period and gave every installment the same start date.
  - [x] 4.6 Early settlement quote and execution
  - [x] 4.7 Drawdown authorize and settle (the `float64` parameters become `Money`)
  - [x] 4.8 Payment and installment reversal
    - 4.1 to 4.8 in `e3e35b9` (`domain/entity/money.go`, `aggregate/account.go`); aggregate, usecase, golden and integration tests green.
  - [x] 4.9 Record each golden difference in `.kiro/specs/decimal-migration/differences.md` as correction or regression
    - Every difference is a correction (for example FLAT 10,000,000/12 summed to 9,999,999.9996). No regressions.

- [x] 5. Usecases (Req 2, 4)
  - [x] 5.1 Record payment, early settlement, reversal (replace the `'f', 2` event amounts with the agreed precision, keeping payload field names)
  - [x] 5.2 EOD usecase, drawdown usecase, funding service and funding wiring
  - [x] 5.3 Remaining usecases that parse amounts (originate limit checks, restructure fee, create transaction)
    - 5.1 to 5.3 in `e3e35b9`; early settlement compares amounts exactly at 4 decimals. `ff840f3` fixed a funding test.

- [x] 6. API types (Req 3)
  - [x] 6.1 `decimal.JSONAmount` that unmarshals numbers and strings and marshals strings. Tests for both input forms and invalid input
    - `pkg/util/decimal/json_amount.go` and tests (`f96966e`).
  - [x] 6.2 Drawdown authorize and settle request types and controllers, with controller tests
    - `controller/drawdown_controller.go` (`e3e35b9`).
  - [x] 6.3 Response types return money as strings. Check every response builder
    - Checked `delivery/rest`, `application/view` and controllers: no float64 money in responses. Only the public calculators return floats (allowlisted). Found and fixed F-44: restructure `new_interest_rate` alias was float64 cut to 4 decimals and rejected the documented string (`62453a6`).
  - [x] 6.4 Update `openapi.yaml` and `openapi.json`
    - Drawdown amount note (`10527bb`).

- [x] 7. Public calculators and analysis (Req 2, 4.3)
  - [x] 7.1 Decide for each function in `public_calculation_controller.go`, `simulate_extra_payment_usecase.go`, `compare_tenors_usecase.go` and `analysis/*` whether it is money. Convert money paths. Put non-money float math on the allowlist with a reason
    - Their schedules come from the exact generator. What-if figures and the DBR solvers (`Solve*`) stay float, allowlisted with reasons (owner-approved: nothing is stored).
  - [x] 7.2 Compare outputs against the golden files and the existing controller tests
    - Golden and controller tests green after `e3e35b9`.

- [ ] 8. Clients (Req 3.4)
  - [x] 8.1 Check the UI `engine` and `services` code, and the BNPL and VCC apps, for `parseFloat`, `Number()` and floating math on money. Replace with string-safe handling or a decimal library
    - Demo apps done in `c7182bc` (F-43). UI simulator and rate conversion in `7092753` (F-50): amounts are whole rupiah (safe integers), rate products and percent-to-fraction go through BigInt with half-up rounding (`src/utils/money.ts`); only the annuity payment target stays float. Checked with a node sweep (89 declining schedules had interest off by 1 rupiah before).
  - [ ] 8.2 `tsc`, linter, `vite build`, manual BNPL and VCC flows
    - `npm run build` (`tsc -b && vite build`) passed 2026-12-04. Manual BNPL and VCC flows need the rebuilt stack (user).

- [x] 9. Remove adapters and finish guard (Req 1, 4)
  - [x] 9.1 Delete `ParseDecimal` and `FormatDecimal`. Allowlist contains only justified entries
    - `10527bb`; 21 allowlist entries, each with a reason.
  - [x] 9.2 Run property tests with more iterations once, and the race tests
    - 2026-12-04: one run with 20x iterations and new seeds (30,000 schedules, 60,000 funding splits, 100,000 component allocations) passed; files restored afterwards. `go test -race ./...` passed.

- [ ] 10. Cleanup and final regression (Req 5)
  - [x] 10.1 `Makefile` fixes (`./cmd/http`, no Redis target). Check that `make build` works
    - `de270b7`.
  - [ ] 10.2 Core `Readme.md` quick start rewritten and tried step by step on a clean checkout
    - Rewritten in `de270b7`; not yet tried on a clean checkout.
  - [x] 10.3 Down migrations for 000004 and 000005. Test up, down, up
    - Added in `de270b7`. All 11 migrations verified up, down, up on 2026-12-04 (`9379123` fixed 000001 down).
  - [x] 10.4 Licence: read `LICENSE`, ask the owner, then make the README statements consistent
    - Owner chose MIT (2026-12-04); BUSL section removed from the core README.
  - [x] 10.5 Update `.kiro/steering/*` and docs
    - Steering (product, tech, endpoints) and release notes (`771c01e`) updated 2026-12-04.
  - [ ] 10.6 Final regression: build, vet, race tests, integration tests, smoke test, UI build
    - 2026-12-04 passed: build of the 3 entrypoints, `go vet`, `go test`, `go test -race`, integration tests, migrations up/down/up, UI build. Smoke test against the rebuilt stack is pending (user runs `docker compose up -d --build`).
  - [x] 10.7 Write the final report mapping findings to fix commits, tests and deferred items
    - `findings.md` "Resolution" section and the final chat report.
