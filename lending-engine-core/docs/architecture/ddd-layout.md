# Domain-Driven Design (DDD) Directory Layout

This document describes the package layout and architecture of the `lending-engine-core` lending engine domain layer, which is located in `internal/pkg/core-engine/domain/`.

---

## 🏗️ Folder Structure Overview

To isolate pure business logic, prevent circular dependencies, and make the domain model easy to test, the domain layer is divided into three sub-packages:

```text
internal/pkg/core-engine/domain/
├── aggregate/
│   ├── account.go               (CreditAccount — state transitions and guards)
│   ├── account_policies.go      (State qualification policies)
│   ├── credit_product.go        (CreditProduct — read-only reference template)
│   ├── funding_source.go        (FundingSource — facility capacity control)
│   ├── journal_posting.go       (BuildJournalEntryIfNeeded double-entry rules)
│   └── payment.go               (Payment — external cash movement)
│
├── entity/
│   ├── billing_statement.go     (BillingStatement — revolving card statement)
│   ├── credit_transaction.go    (CreditTransaction — append-only ledger transaction)
│   ├── funding_allocation.go    (FundingAllocation — source-to-account mapping)
│   ├── installment_schedule.go  (InstallmentSchedule — term loan schedule period)
│   └── journal.go               (JournalEntry and JournalLine GL ledger items)
│
├── service/
│   ├── cap_policy.go            (Interest/penalty capping math)
│   ├── funding_allocator.go     (Proportional repayment/reversal distribution)
│   ├── interest_calculator.go   (Daily interest & penalty calculator)
│   ├── payment_allocator.go     (FIFO waterfall component distributor)
│   └── schedule_generator.go    (Annuity and flat schedule generator)
│
└── valueobject/
    ├── account_state.go         (AccountState type and states)
    ├── allocation_status.go     (AllocationStatus type and states)
    ├── facility_status.go       (FacilityStatus type and states)
    ├── funding_source_type.go   (FundingSourceType type and types)
    ├── overpayment_handling.go   (OverpaymentHandling type and options)
    ├── repayment_structure.go   (RepaymentStructure type and options)
    ├── schedule_state.go        (ScheduleState type and states)
    ├── statement_state.go       (StatementState type and states)
    └── transaction_type.go      (TransactionType type and types)
```

---

## 🏷️ Domain Object Classifications

### 1. Aggregate Roots (`domain/aggregate/`)
Aggregate Roots are the primary consistency boundaries of the domain. Any state changes, balance mutations, or event emissions must occur through an Aggregate Root.
*   **`CreditAccount`**: The primary consistency boundary. All lifecycle events, state transitions, balance updates, and payment allocations are validated and driven through it.
*   **`FundingSource`**: Manages the available limits, allocation capacity, and utilization of funding sources independently of any individual borrower account.
*   **`Payment`**: Tracks external cash-in records. Possesses its own lifecycle (pending, completed, reversed) and external references.
*   **`CreditProduct`**: Represents the template configuration used to snapshot terms during origination.

> ⚠️ **Rule:** Aggregate Roots must never import repository interfaces or contain database-access logic. They must consist of pure, in-memory business rules.

### 2. Domain Entities (`domain/entity/`)
Entities are objects with unique identifiers whose identities persist over time but do not act as independent aggregate roots. They are always owned and accessed via their parent Aggregate Root.
*   **`InstallmentSchedule`** & **`BillingStatement`**: Owned and updated through the `CreditAccount` aggregate root.
*   **`FundingAllocation`**: Owned by `FundingSource` but holds a reference linking back to the `CreditAccount` ID.
*   **`CreditTransaction`** & **`JournalEntry`**: Immutable, append-only records. Once created, they are never updated or deleted.

### 3. Domain Value Objects (`domain/valueobject/`)
Value Objects model business attributes or configurations that have no identity. They are immutable and reside in their own dedicated files within the `valueobject/` folder, ensuring a clean 1-file-per-type structure.

### 4. Domain Services (`domain/service/`)
Domain Services contain stateless calculation logic that does not naturally belong to a single entity or aggregate root.
*   **`ScheduleGenerator`**: Handles PMT formula and flat schedule amortization calculations.
*   **`InterestCalculator`**: Computes daily declining-balance interest and penalty limits.
*   **`PaymentAllocator`**: Executes repayment waterfalls across schedules and statement dues.
*   **`FundingAllocator`**: Distributes disbursement limits and repayment allocations proportionally across funding sources.

---

## 🔄 Acyclic Dependency Graph

To prevent package dependency cycles (`import cycle not allowed`), the domain package enforces a strict unidirectional dependency graph:

```mermaid
graph TD
    subgraph domain ["Domain Layer"]
        aggregate["domain/aggregate (Root Aggregates)"]
        service["domain/service (Pure Calculations)"]
        entity["domain/entity (Domain Entities)"]
        valueobject["domain/valueobject (Value Objects)"]
    end

    aggregate --> service
    aggregate --> entity
    aggregate --> valueobject
    service --> entity
    service --> valueobject
    entity --> valueobject
```

### Dependency Rules:
1.  **`domain/aggregate`** is the top-level domain package. It is allowed to import from `domain/service` (to run calculations), `domain/entity` (to mutate child structs), and `domain/valueobject`.
2.  **`domain/service`** is allowed to import from `domain/entity` to perform calculations on lists of entities (e.g., schedules, statements) and `domain/valueobject`, but it **cannot** import from `domain/aggregate`.
3.  **`domain/entity`** is allowed to import from `domain/valueobject` but **cannot** import from `domain/aggregate` or `domain/service`.
4.  **`domain/valueobject`** is the absolute leaf domain package. It cannot import any other domain sub-package.
5.  **No Layer Violation**: No package under `domain/` is ever allowed to import from packages in the `usecase/`, `repository/`, or `delivery/` layers.

---

## 🧩 Decoupled Module Contexts

To avoid violating Bounded Context limits, the outbox processor in the `module` package is separate from the `core-engine` domain:
*   `internal/pkg/module` has its own copy of the `OutboxEvent` definition in its `repository/` layer.
*   It also maintains its own specific domain value objects (e.g. `company_status.go`, `window_size.go`, etc.) in `internal/pkg/module/domain/valueobject/`.
*   This ensures that the transactional outbox worker in the module layer does not introduce cross-dependencies or cycle locks back to `core-engine/domain/entity` types.

