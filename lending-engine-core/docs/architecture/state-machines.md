# State Machines

State transitions in `lending-engine-core` are explicitly defined. All transitions are enforced inside the **Aggregate Root methods** (`CreditAccount`). Invalid transitions return errors, preventing invalid operations.

---

## 1. Credit Account State Lifecycle

The account state represents the high-level standing of a credit account. It determines whether drawdowns are permitted and whether interest/penalty accruals are active.

```mermaid
stateDiagram-v2
    [*] --> PENDING: Account Created (BuildCreditAccount)
    PENDING --> ACTIVE: Disburse() called

    ACTIVE --> IN_ARREARS: EOD LateDetection() — schedule/statement past due
    IN_ARREARS --> ACTIVE: All Arrears Fully Paid

    IN_ARREARS --> "DEFAULT": DPD > default_dpd_threshold (EOD)

    ACTIVE --> FROZEN: Admin Freeze / Fraud Suspected
    IN_ARREARS --> FROZEN: Admin Freeze
    FROZEN --> ACTIVE: Admin Unfreeze
    FROZEN --> IN_ARREARS: Admin Unfreeze (if still in arrears)

    ACTIVE --> CLOSED: Fully Repaid / CheckForClosure()
    IN_ARREARS --> CLOSED: Settled
    "DEFAULT" --> CLOSED: Settled / Recovered via Collection

    "DEFAULT" --> WRITE_OFF: EOD CheckForWriteOff() — DaysInArrears >= default_dpd_threshold + 180
    WRITE_OFF --> CLOSED: Recovery Payment Received

    WRITE_OFF --> [*]
    CLOSED --> [*]
```

### Account States (Defined in `domain/valueobject/account_state.go`)

| State | Code | Description | Accruals Allowed? |
| :--- | :--- | :--- | :--- |
| **PENDING** | `PENDING` | Account created. Awaiting first disbursement. | No |
| **ACTIVE** | `ACTIVE` | In good standing. No overdue obligations. | Yes |
| **IN_ARREARS** | `IN_ARREARS` | Has at least one schedule/statement past due date. | Yes (Interest + Penalty) |
| **DEFAULT** | `DEFAULT` | DPD exceeds `default_dpd_threshold`. Write-off armed when `DaysInArrears >= default_dpd_threshold + 180`. | **Frozen** (No interest/penalty) |
| **FROZEN** | `FROZEN` | Operations halted by admin override. | **Frozen** (No interest/penalty) |
| **WRITE_OFF** | `WRITE_OFF` | Debt classified as unrecoverable. Written off balance sheet. | No |
| **CLOSED** | `CLOSED` | Terminal state. All obligations settled in full. | No |

> [!NOTE]
> **Frozen State Semantics (Finalized Rules):**
> 1. **EOD Processing Scope**: Accounts in the `FROZEN` state are included in the daily EOD batch processing scope to ensure they continue calculating DPD and updating `days_past_due` / `days_in_arrears`.
> 2. **Accrual Bypass**: All interest and penalty accruals are skipped for `FROZEN` accounts.
> 3. **Write-off Ineligibility**: `FROZEN` accounts are ineligible for both automatic and manual write-offs. To perform a write-off, the account must first be unfrozen (which recalculates its state based on DPD, transitioning it to `DEFAULT` if DPD exceeds the threshold), and only then can it transition to `WRITE_OFF`.

---

## 2. Drawdown / Disbursement Lifecycle

Used for tracking credit drawdowns (VCC card swipes, cash advances, or merchant checkouts).

```mermaid
stateDiagram-v2
    [*] --> PENDING: Payout/Transfer Initiated

    PENDING --> AUTHORIZED: Limit Reserved (Auth Hold)
    PENDING --> FAILED: Payout/Auth Initialization Failed

    AUTHORIZED --> SETTLED: Capture Confirmed / Settled
    PENDING --> SETTLED: Immediate Payout

    AUTHORIZED --> CANCELLED: Auth Expired / Manually Voided

    AUTHORIZED --> FORCE_SETTLED: Admin Force Resolution
    PENDING --> FORCE_SETTLED: Admin Force Resolution

    SETTLED --> REFUNDED: Merchant Refund / Return of Funds
    FORCE_SETTLED --> REFUNDED: Merchant Refund
```

---

## 3. Installment Schedule Lifecycle

Applies only to `RepaymentStructure = INSTALLMENT_BASED` or `BULLET_REPAYMENT`. Pre-generated at disbursement.

```mermaid
stateDiagram-v2
    [*] --> PENDING: Pre-generated at Disburse()

    PENDING --> LATE: EOD LateDetection() — today > due_date
    PENDING --> PAID: ProcessInstallmentPayment() — fully cleared

    LATE --> PAID: ProcessInstallmentPayment() — fully cleared late
    PENDING --> RESTRUCTURED: Loan Restructured
    LATE --> RESTRUCTURED: Loan Restructured

    PAID --> [*]
    RESTRUCTURED --> [*]
```

---

## 4. Billing Statement Lifecycle

Applies only to `RepaymentStructure = STATEMENT_BASED`. Generated monthly on the cut-off date.

```mermaid
stateDiagram-v2
    [*] --> UNBILLED: New Billing Cycle Started

    UNBILLED --> ISSUED: Cut-off Date Reached (GenerateBillingStatement)

    ISSUED --> PARTIALLY_PAID: Payment Received (Partial)
    ISSUED --> PAID: Payment Received (Fully cleared)
    ISSUED --> OVERDUE: EOD LateDetectionStatement() — today > due_date

    PARTIALLY_PAID --> PAID: Remaining Cleared
    PARTIALLY_PAID --> OVERDUE: EOD LateDetectionStatement() — today > due_date

    OVERDUE --> PARTIALLY_PAID: Partial Payment Received
    OVERDUE --> PAID: Fully Cleared
```

---

## 5. Payments Lifecycle

Represents individual payment entries received from gateways.

```mermaid
stateDiagram-v2
    [*] --> PENDING: Payment Received / Awaiting Clearing

    PENDING --> COMPLETED: Clearing/Settlement Confirmed
    PENDING --> FAILED: Rejection / Gateway Failure

    COMPLETED --> REVERSED: Admin Chargeback / Dispute Reversed

    COMPLETED --> [*]
    FAILED --> [*]
    REVERSED --> [*]
```
