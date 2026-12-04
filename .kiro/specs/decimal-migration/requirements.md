# Requirements: Decimal Money Migration

## Introduction
Replaces `float64` arithmetic in all financial paths with an exact decimal type. Money is stored as `DECIMAL(20,4)` and moved as strings, but arithmetic goes through `ParseDecimal` into `float64`. Source plan tasks: 10, 12 (final docs, build files and regression).

Depends on: golden tests from `security-fixes`.

## Requirements

### Requirement 1: Single money wrapper
**User Story:** As a developer, I want one money API, so that no code does its own float math.

#### Acceptance Criteria
1. The system SHALL use `shopspring/decimal` behind `pkg/util/decimal` as the only way to parse, add, subtract, multiply, divide, compare and format money.
2. [NEEDS OWNER DECISION] The rounding rule SHALL be confirmed before use. Proposed: half-up at 4 decimal places, display at the currency's precision.
3. WHEN a string is empty or invalid THEN parsing SHALL return an error where the caller can act on it, not silently zero where the value is required.
4. Formatting SHALL always produce 4 decimal places for stored values.

### Requirement 2: Exact calculations
**User Story:** As a lender, I want schedules and allocations to be exact, so that cents never go missing.

#### Acceptance Criteria
1. WHEN a schedule is generated THEN the principal parts SHALL sum exactly to the original principal, with rounding differences placed in the last installment.
2. WHEN a payment is allocated THEN the allocated parts SHALL sum exactly to the amount paid, and no balance SHALL go negative.
3. WHEN funding allocation distributes an amount THEN the parts SHALL sum exactly to the amount.
4. WHEN interest, penalty and the OJK cap are calculated THEN the results SHALL be computed in decimal, and the total non-principal cost SHALL NOT exceed the cap.
5. WHEN `0.1 + 0.2` is computed THEN the result SHALL equal `0.3`.
6. A 1,000-installment schedule SHALL reconcile to the cent.

### Requirement 3: API and type changes
**User Story:** As an API client, I want money values as strings, so that I do not lose precision.

#### Acceptance Criteria
1. WHEN drawdown authorize or settle bodies carry amounts THEN they SHALL accept decimal strings. IF numeric JSON values are still sent THEN the system SHALL accept them during a documented transition period.
2. Responses SHALL return money as strings.
3. `openapi.yaml` and `openapi.json` SHALL describe the money fields as strings.
4. The UI and demo apps SHALL not use `parseFloat` for money values they calculate.

### Requirement 4: Regression control
**User Story:** As the maintainer, I want every numeric change reviewed, so that no regression is hidden.

#### Acceptance Criteria
1. WHEN a component is converted THEN the golden suite SHALL run before and after, and each difference SHALL be reviewed and recorded as a correction or a bug.
2. Property tests SHALL cover: allocations sum to the payment, schedules sum to the principal, no negative balances.
3. A guard test or lint rule SHALL fail the build if `float64` is used in the financial packages (domain, usecase money paths, repositories).

### Requirement 5: Final cleanup and regression
**User Story:** As a new contributor, I want the repo to say what is true, so that setup works the first time.

#### Acceptance Criteria
1. The `Makefile` SHALL build and run `./cmd/http` and SHALL NOT reference Redis if Redis is unused.
2. The core `Readme.md` quick start SHALL use Postgres, the real config files and the real commands.
3. Migrations 000004 and 000005 SHALL have down migrations.
4. [NEEDS OWNER DECISION] The MIT versus BUSL 1.1 statements SHALL be made consistent.
5. `.kiro/steering` files SHALL describe the final behavior.
6. WHEN the final regression runs THEN build, vet, race tests, integration tests, `scripts/smoke-test.sh` and the UI build SHALL pass.
7. A final report SHALL map each finding to its fix commit, test and any deferred item with the reason.
