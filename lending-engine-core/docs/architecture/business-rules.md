# Business Rules & Calculations

This document details the core calculations, rules, and mathematical principles implemented within the domain aggregate root `CreditAccount` of the `lending-engine-core` lending engine.

---

## 1. Origination & Immutable Snapshots

To ensure compliance and auditability, all product configuration parameters are **snapshotted** from the product template to the `credit_accounts` row at origination. Subsequent changes to the product template will **never** modify the terms of an active credit account.

Key snapshotted fields include:
- `repayment_structure` (`INSTALLMENT_BASED | BULLET_REPAYMENT | STATEMENT_BASED`)
- `interest_rate`, `penalty_rate`
- `repayment_allocation_order` (default: `"PENALTY,FEE,INTEREST,PRINCIPAL"`)
- `overpayment_handling` (`ADVANCE_PAYMENT | PRINCIPAL_REDUCTION`)
- `arrears_tolerance_period`, `default_dpd_threshold`

---

## 2. Repayment Waterfall Allocation

When a payment is received, it is processed within a database transaction under a pessimistic lock. The allocation applies a **waterfall allocation** using two rules:

1. **FIFO (First-In, First-Out)**: Unpaid schedules or statements are sorted by `DueDate ASC` to clear the oldest outstanding obligations first.
2. **Repayment Component Priority**: Within each schedule/statement, funds are allocated sequentially according to the `repayment_allocation_order` configuration. The default order is:

   **Penalty Due** → **Fee Due** → **Interest Due** → **Principal Due**

### Excess Payments (Overpayment)
If the payment amount exceeds the total outstanding obligations:
- **`ADVANCE_PAYMENT`**: The remaining amount is added to `account.AdvancePaymentBalance`. It will be automatically used to clear future installments/statements as they become due.
- **`PRINCIPAL_REDUCTION`**: The remaining amount is immediately deducted from the account's principal outstanding balance (`eod_balance_principal`), reducing the principal and future interest calculations.

## 3.0 Interest Accrual

`lending-engine-core` supports two types of interest accrual, which dictate how and when interest is calculated.

### FLAT Interest
In a `FLAT` interest structure, the **total interest for the entire loan tenor is calculated upfront** at origination and then divided equally across all installment schedules.

**Formula:**
```
Total Interest      = Principal × rate × (tenor_days / days_in_year)
Interest per period = Total Interest / number_of_installments
```

**Day-Count Convention (30/360):**
| Period Unit | Days per Period |
| :--- | :--- |
| `MONTH` | 30 |
| `WEEK` | 7 |
| `YEAR` | `days_in_year` value |

**Accrual Timing:** Calculated **once at origination** (disbursement). `ExpectedInterestAmt` and `DueInterestAmt` on every installment schedule are set immediately. The EOD process does **not** change what the borrower owes; it only recognises the earned part in the ledger (see "Interest recognition" below).

---

### DECLINING_BALANCE Interest
In a `DECLINING_BALANCE` structure, interest is calculated on the **remaining outstanding principal** using the annuity (PMT) formula. A full amortization table is generated upfront at disbursement, and that table is the interest the borrower pays.

#### Upfront Projection (Amortization Table)

**PMT formula (Equal Installment / Annuity):**
```
Period Rate (r)  = annual_rate / periods_per_year
PMT              = (Principal × r) / (1 − (1 + r)^(−n))

For each period i:
  Interest[i]    = Outstanding[i−1] × r
  Principal[i]   = PMT − Interest[i]
  Outstanding[i] = Outstanding[i−1] − Principal[i]
```
> The final installment's principal is clamped to the remaining outstanding balance to eliminate rounding drift.

**Accrual Timing:** The schedule is what the borrower owes. EOD does **not** add daily interest on top of it (owner decision F-17, 2026-12-04; before, DECLINING_BALANCE loans were charged the scheduled interest plus a daily accrual on the balance, about twice the interest).

---

### Interest recognition (installment and bullet accounts, FLAT and DECLINING_BALANCE)

Each installment's scheduled interest is earned evenly per day over its period, from the schedule's `start_date` to its `due_date`:

```
earned(installment, today) = expected_interest × days_elapsed / days_in_period   (0 before the period, all of it from the due day)
```

Each EOD run books the increase in earned interest since the previous runs as one `INTEREST_ACCRUAL` transaction (`Dr: INTEREST_RECEIVABLE` / `Cr: INTEREST_INCOME`). The amount owed on the schedule does not change. Recognition stops while the account is `DEFAULT` or `FROZEN` (non-accrual).

Example: an installment with 300 interest over 30 days. After 15 days 150 is earned; if 100 was booked before, the run books 50.

Revolving (`STATEMENT_BASED`) accounts have no schedule interest. Their interest still accrues daily on the statement balance (`principal × annual_rate / days_in_year`) and is added to the statement; that accrual is both what the borrower owes and what the ledger books.

**`days_in_year` options** (statement accrual and FLAT schedule projection):

| Value | Convention | Description |
| :--- | :--- | :--- |
| `360` | Banker's Rule (30/360) | Fixed 360 days — slightly higher daily rate |
| `365` | Exact Interest | Fixed 365 days |
| `ACTUAL` | Actual/Actual | 365 or 366 depending on whether the current year is a leap year |

### Early settlement (F-16)

The quote charges the outstanding principal, unpaid fees and penalties, and per installment the interest earned up to today minus the interest already paid on it (never more than its unpaid interest). Interest for days that have not passed is waived and shown as `interest_waiver`. Executing the settlement books any earned interest not yet recognised, then repays each component; the schedules keep their projected interest in `expected_interest_amount` as a record.

---

### Comparison Table

Loan: **Rp 10.000.000**, rate **12% p.a.**, tenor **12 bulan**, `days_in_year = 360`.

**FLAT** — equal principal + equal interest every installment:

| Installment | Principal | Interest | Total Payment |
| :---: | :--- | :--- | :--- |
| 1–12 (each) | Rp 833.333 | Rp 100.000 | Rp 933.333 |
| **Total** | **Rp 10.000.000** | **Rp 1.200.000** | **Rp 11.200.000** |

**DECLINING_BALANCE** — fixed total payment ≈ **Rp 888.488** per month:

| Installment | Principal | Interest | Outstanding |
| :---: | :--- | :--- | :--- |
| 1 | Rp 788.488 | Rp 100.000 | Rp 9.211.512 |
| 2 | Rp 796.364 | Rp 92.115 | Rp 8.415.148 |
| 3 | Rp 804.318 | Rp 84.151 | Rp 7.610.830 |
| … | … | … | … |
| 12 | Rp 880.704 | Rp 8.789 | Rp 0 |
| **Total** | **Rp 10.000.000** | **~Rp 661.856** | — |

> ✅ **Key insight:** FLAT total interest = **Rp 1.200.000** vs DECLINING_BALANCE ≈ **Rp 661.856** — nearly half, because declining balance only charges interest on the remaining outstanding principal each period.

---

## 3. End-of-Day (EOD) Calculations

EOD runs as a batch process to reconcile balances, detect late payments, accrue interest/penalties, and perform transitions.

### 3.1 Transaction Watermark Pattern
To optimize EOD and avoid scanning the entire history of transactions, `lending-engine-core` uses a watermark timestamp:

**New Principal** = **Current Principal** + **Sum(Disbursements)** - **Sum(Principal Repayments)**
*(where transaction CreatedAt > last processed watermark)*

The `eod_balance_principal_last_processed_transaction` watermark is updated to the maximum `CreatedAt` of the transactions processed in the current run.

### 3.2 Late Detection, Arrears Tolerance & DPD

Late detection runs during daily EOD processing to identify late schedules or overdue statements, calculate Days Past Due (DPD), and update the account state.

#### 1. Days Past Due (DPD) Calculation
DPD is formally defined as:
```
days_past_due = max(0, CurrentBusinessDate - DueDate)
```
* **Today == DueDate**: DPD = 0 (On Time)
* **Today == DueDate + 1**: DPD = 1 (Late)

#### 2. Schedule vs. Account Level Separation (Arrears Tolerance)
* **Schedule/Statement Level**: Individual repayment schedules transition to `LATE` and billing statements transition to `OVERDUE` immediately on the day after the due date (when `days_past_due > 0`).
* **Account Level**: The account-level `days_past_due` tracks the maximum DPD across all outstanding obligations:
  ```
  account.days_past_due = max(schedule.days_past_due)
  ```
  The account state transitions to `IN_ARREARS` only after the `arrears_tolerance_period` has been exceeded. As long as the account's DPD is within the tolerance window, the account state remains `ACTIVE` (in good standing).

#### 3. Default Tolerance Behavior
If `arrears_tolerance_period` is set to `0` (the default configuration), the account transitions to `IN_ARREARS` immediately on the day after the due date (when DPD = 1), matching the behavior of a system without grace periods.

#### 4. Status Decision Pseudocode
```text
// Schedule/Statement State Evaluation
for each schedule in account.schedules {
    if !schedule.is_paid && (CurrentBusinessDate > schedule.due_date) {
        schedule.days_past_due = CurrentBusinessDate - schedule.due_date
        schedule.state = LATE
    } else {
        schedule.days_past_due = 0
    }
}

// Account State Evaluation
account.days_past_due = max(schedule.days_past_due for schedule in account.schedules)
account.days_in_arrears = account.days_past_due

if account.days_past_due > account.arrears_tolerance_period {
    if account.state == ACTIVE {
        account.state = IN_ARREARS
    }
} else {
    if account.state == IN_ARREARS {
        account.state = ACTIVE
    }
}
```

#### 5. Days In Arrears Mirroring
**Days In Arrears** (`days_in_arrears`) is a **mirror of the account's `days_past_due`** — set to the same `max(schedule.days_past_due)` value each EOD run. It is **not** a calendar counter of how long the account has been in a specific state. Its maximum value is tracked in `days_in_arrears_max` for historical reporting.

#### 6. Numerical Examples
Using a product configuration with **`arrears_tolerance_period = 5 days`** and an installment with **`due_date = 1 Jan`**:

* **Example A: Today is 3 Jan**
  * Current Date = 3 Jan, Due Date = 1 Jan
  * DPD = 3 Jan - 1 Jan = 2 days
  * **Schedule State**: `LATE` (since DPD = 2 > 0)
  * **Account State**: `ACTIVE` (since `DPD = 2 <= tolerance = 5`)
  * *Result*: Individual obligation is late, but the account remains in good standing.

* **Example B: Today is 7 Jan**
  * Current Date = 7 Jan, Due Date = 1 Jan
  * DPD = 7 Jan - 1 Jan = 6 days
  * **Schedule State**: `LATE` (since DPD = 6 > 0)
  * **Account State**: `IN_ARREARS` (since DPD = 6 > tolerance = 5)
  * *Result*: Account is marked in arrears because DPD exceeded the 5-day tolerance.

---

### 3.3 Penalty Accrual

#### Canonical Formula

```
Daily Penalty Accrued = due_principal_amount × penalty_rate
```

Where `due_principal_amount` is the **unpaid principal portion of a single late schedule or statement** — not the total outstanding loan balance.

#### Term Definitions

| Term | Definition | Scope |
| :--- | :--- | :--- |
| `due_principal_amount` | The unpaid principal component of a specific repayment obligation (installment or statement) that has **already passed its due date**. This is the correct penalty basis. | Per-schedule / per-statement |
| `outstanding_principal` (`eod_balance_principal`) | The total remaining principal balance of the entire loan, including both overdue and **not-yet-matured** future installments. This is an accounting balance, **not** the penalty basis. | Account-level |

> [!IMPORTANT]
> **Architectural Decision Record (ADR):** The lending engine always calculates penalties using the `due_principal_amount` of each individual late obligation. `outstanding_principal` must **never** be used as the penalty base for installment-based products, because it would apply charges against principal that has not yet matured — a liability that rightfully belongs to future periods. This protects borrowers from disproportionate penalties and ensures regulatory compliance.

#### Numerical Comparison: Why This Matters

Consider a term loan with 3 equal installments and one late obligation:

| Parameter | Value |
| :--- | :--- |
| Loan Principal | Rp 30,000,000 |
| Number of Installments | 3 |
| Principal per Installment | Rp 10,000,000 |
| Installment #1 State | `LATE` (not yet paid) |
| Installments #2 and #3 | `PENDING` (not yet due) |
| `penalty_rate` | 0.1% per day |

**Outstanding Principal** = Rp 30,000,000 (total remaining principal, including unmatured #2 and #3)

**Due Principal Amount** = Rp 10,000,000 (only the principal of the LATE installment #1)

| Penalty Basis | Formula | Daily Penalty |
| :--- | :--- | :--- |
| ❌ Outstanding Principal | 30,000,000 × 0.1% | **Rp 30,000** |
| ✅ Due Principal Amount | 10,000,000 × 0.1% | **Rp 10,000** |

The difference is **3×** here. In a long-tenor mortgage (e.g. 240 installments), the ratio can exceed **100×**. Using `outstanding_principal` as the basis would be commercially unreasonable and legally indefensible.

#### Additional Rules

* **Accrual Timing**: Penalty accrual starts **immediately** after the original due date (on the day after due date / when schedule state is `LATE` and schedule `days_past_due > 0`), regardless of the account-level tolerance window. In Example A above (3 Jan), the schedule will accrue daily penalty for 2 days even though the account state is still `ACTIVE`.
* **Accrual Guards**: Accrual is **completely paused** if the account state is `FROZEN` or `DEFAULT`.

  > [!IMPORTANT]
  > **Business Rule Requires Clarification**
  > The business specification does not define whether Days Past Due (DPD) / Days In Arrears should continue increasing or be suspended while an account is administratively frozen (`FROZEN`).
  >
  > **Implementation Note (Current Behavior):**
  > In the current implementation, `FROZEN` accounts are excluded from the standard daily EOD batch processing, and therefore DPD is not updated as part of that batch run. This implementation behavior should not be interpreted as the normative business rule for DPD progression during administrative freezes.

* **BNPL / Bullet Repayment Note**: For single-installment products, `due_principal_amount` equals `outstanding_principal` at maturity since there is only one schedule. The formula is consistent; there is no practical difference for bullet loans.
* **Interest & Penalty Cap**: If `enable_interest_penalty_cap` is true, the sum of accrued interest and penalties cannot exceed `interest_penalty_cap_percentage` of the `original_principal`.

#### Cap Enforcement Mechanics

**1. Prorate, not skip**

When the remaining headroom is smaller than the amount that would normally accrue, the engine **prorates the accrual down to exactly fill the headroom** — it does not skip the day entirely.

```
cap_amount     = original_principal × interest_penalty_cap_percentage
current_total  = paid_interest + due_interest + paid_penalty + due_penalty
headroom       = cap_amount - current_total

if headroom ≤ 0 → accrue 0 (already at cap)
if accrual > headroom → accrue exactly headroom (prorate)
if accrual ≤ headroom → accrue in full
```

**2. Priority: Interest is preferred over Penalty**

In the EOD execution order, `AccrueInterest()` is called **before** `AccruePenalty()`. Both methods read the same shared counters (`due_interest`, `due_penalty`, `paid_interest`, `paid_penalty`) to compute remaining headroom. Because `AccrueInterest()` runs first and writes its result back to `c.DueInterest` **before** `AccruePenalty()` reads that field, penalty always gets whatever headroom is left after interest.

If the remaining headroom is 100 and both interest and penalty each want to accrue 80 on the same day:

| Step | Action | Headroom remaining |
| :--- | :--- | :--- |
| 1 | `AccrueInterest()` accrues 80 (fits fully) | 100 → 20 |
| 2 | `AccruePenalty()` reads headroom = 20, prorates penalty to 20 | 20 → 0 |

**3. Cap check happens inside each method — at call time**

There is no external pre-check before calling `AccrueInterest()` or `AccruePenalty()`. The cap guard is embedded inside each method:
- `AccrueInterest()`: checks and prorates **before** mutating any state.
- `AccruePenalty()`: computes headroom **before** iterating schedules, then passes `headroom - totalPenaltyAccrued` to each schedule's `AccruePenaltyCapped()` call, shrinking the available room schedule-by-schedule within the same EOD run.

**4. Numerical Example**

Scenario:

| Parameter | Value |
| :--- | :--- |
| `original_principal` | Rp 10,000,000 |
| `interest_penalty_cap_percentage` | `1.0` (100%) |
| `cap_amount` | Rp 10,000,000 |
| Cumulative `paid_interest + due_interest + paid_penalty + due_penalty` | Rp 9,950,000 |
| Remaining headroom | Rp 50,000 |
| Interest that would accrue today (uncapped) | Rp 60,000 |
| Penalty that would accrue today (uncapped) | Rp 40,000 |

EOD execution:

| Step | Method | Headroom before | Accrual attempted | Accrual applied | Headroom after |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | `AccrueInterest()` | 50,000 | 60,000 | **50,000** (capped) | 0 |
| 2 | `AccruePenalty()` | 0 | 40,000 | **0** (already at cap) | 0 |

Result: Only Rp 50,000 of interest is accrued. Penalty accrues nothing. Total cumulative = Rp 10,000,000 exactly.

> [!NOTE]
> If the scenario were reversed (penalty runs first), penalty would take the Rp 50,000 and interest would get nothing. This does not happen — the engine always runs interest first.

### 3.4 Write-Off Auto-Trigger

Write-off is triggered by **one condition** checked atomically in a single EOD pass:

> **Account state is `DEFAULT`** AND **`DaysInArrears >= default_dpd_threshold + 180`**

Both conditions must be true simultaneously.

> [!IMPORTANT]
> **Business Rule Requires Clarification**
> The business rules do not define whether a `FROZEN` account is eligible for automatic or manual write-off without first being unfrozen.
>
> **Implementation Note (Current Behavior):**
> The current implementation requires the account state to be `DEFAULT` for both automatic write-off (`CheckForWriteOff`) and manual write-off (`WriteOff`). Therefore, `FROZEN` accounts are currently ineligible for both automatic and manual write-offs. This reflects the current implementation and not necessarily the intended business specification.

**Semantics of each component:**

| Component | Meaning | Start of Count |
| :--- | :--- | :--- |
| `DaysInArrears` | Mirror of `DaysPastDue` — the maximum DPD across all `LATE`/`OVERDUE` obligations, updated each EOD run | Day the first obligation went past due |
| `default_dpd_threshold` | Number of days past due at which the account enters `DEFAULT` (product config, e.g. 90) | — |
| `+ 180` | Fixed extension: 180 calendar days beyond the default threshold before write-off fires | — |

**Example** — `default_dpd_threshold = 90`:
- Day 0: obligation first becomes overdue → DPD starts accumulating
- Day 91 (DPD > 90): EOD `CheckForDefault()` fires → state → `DEFAULT`
- Day 270 (90 + 180): EOD `CheckForWriteOff()` fires → state → `WRITE_OFF`

**EOD execution order within a single account pass:**
1. `UpdateEodBalance()` — reconcile principal
2. `LateDetection()` / `LateDetectionStatement()` — compute DPD and set `IN_ARREARS`
3. `AccrueInterest()` / `AccruePenalty()` — daily accruals
4. `CheckForDefault()` — promotes `IN_ARREARS` → `DEFAULT` if DPD > threshold
5. `CheckForWriteOff()` — promotes `DEFAULT` → `WRITE_OFF` if DPD >= threshold + 180

Steps 4 and 5 run in sequence: an account can transition from `IN_ARREARS` → `DEFAULT` → `WRITE_OFF` within a **single EOD run** if the DPD thresholds are both exceeded on the same day (e.g., thresholds are very low or the account was frozen/missed during previous runs).

> **Implementation Note (Current Behavior - EOD Batch Scope):**
> The standard daily EOD batch execution scope (controlled by `ListActiveAccounts`) only queries accounts in `ACTIVE`, `IN_ARREARS`, or `DEFAULT` states. Accounts in the `FROZEN` state are excluded from the standard daily batch processing.

When write-off triggers (automatically or through `POST /credit-accounts/{id}/write-off`), everything outstanding is written off (owner decision F-22, 2026-12-04):

| Component | Amount | Transaction | Journal |
| :--- | :--- | :--- | :--- |
| Principal | outstanding balance (`eod_balance_principal`) | `WRITE_OFF` | `Dr: BAD_DEBT_EXPENSE / Cr: PRINCIPAL_PORTFOLIO` |
| Interest | interest recognised in the ledger and not paid | `WRITE_OFF_INTEREST` | `Dr: BAD_DEBT_EXPENSE / Cr: INTEREST_RECEIVABLE` |
| Penalty | unpaid penalty | `WRITE_OFF_PENALTY` | none (penalty income is cash basis) |
| Fee | unpaid fee | `WRITE_OFF_FEE` | none (fee income is cash basis) |

Scheduled interest that was never earned was never booked, so it is cleared without a journal. Unpaid schedules and statements are zeroed and marked `WRITTEN_OFF`; the account's due amounts and principal balance become 0. The `ACCOUNT_WRITTEN_OFF` event carries the four amounts (`fee_written_off` was added) and `ACCOUNT_CLOSED` follows.


---

## 4. Restructure & Reamortization

This section defines the mathematical calculation rules for restructuring active credit accounts. Restructuring converts unpaid installment schedules into a new repayment schedule using a new interest rate and tenor.

### 4.1 PROPORTIONAL Strategy

The **PROPORTIONAL** strategy re-calculates the installment schedules from scratch based on the account's remaining outstanding principal. The calculation is mathematically identical to a new loan origination:
- **Base Principal ($P$)**: The remaining outstanding principal balance at the time of restructuring (`eod_balance_principal`), as explicitly defined by the existing documentation and implementation.
- **Annual Interest Rate ($R$)**: The new annual interest rate (`new_rate`).
- **Tenor ($N$)**: The new number of installments (`new_tenor` / `new_installments`).

The schedule generation formulas are defined by the account's `interest_type`:

#### 1. FLAT Interest Type
For `FLAT` loans, interest is calculated upfront based on the remaining principal and new tenor, then distributed equally:

```latex
TenorDays = N * d_period
```

where `d_period` is the number of days per repayment period unit (e.g., 30 days for `MONTH`, 7 days for `WEEK`).

```latex
TotalInterest = P * R * (TenorDays / DaysInYear)
PeriodicInterest = TotalInterest / N
PeriodicPrincipal = P / N
```

The periodic installment amount (PMT) is:

```latex
PMT = PeriodicPrincipal + PeriodicInterest
```

#### 2. DECLINING_BALANCE Interest Type
For `DECLINING_BALANCE` loans, the periodic payment is computed using the standard Annuity PMT formula:

```latex
PMT = (P * r) / (1 - (1 + r)^(-N))
```

where:
- `r` is the periodic interest rate:
  - For `MONTH` or `MONTHS`: `r = R / 12`
  - For `WEEK` or `WEEKS`: `r = R / 52`
  - For `DAY` or `DAYS`: `r = R / DaysInYear`
- `N` is the number of installments.

For each period $i$ from 1 to $N$:

```latex
Interest_i = Outstanding_{i-1} * r
Principal_i = PMT - Interest_i
Outstanding_i = Outstanding_{i-1} - Principal_i
```

*Rounding and Adjustments:*
- Outstanding principal balance $P_i$ and interest amounts are computed with a precision of 4 decimal places.
- To eliminate accumulated rounding discrepancies, the final installment's principal is clamped exactly to the remaining outstanding principal:

```latex
Principal_N = Outstanding_{N-1}
Outstanding_N = 0
```

---

### 4.2 LAST_INSTALLMENT Strategy

The **LAST_INSTALLMENT** strategy performs reamortization by keeping the PMT (Expected Principal + Expected Interest) of the oldest unpaid schedule from the pre-restructure schedule list.
- **Installments $1$ to $N-1$**: The periodic installment amount is set to the pre-restructured PMT. The interest portion for each period is calculated as `Outstanding_{i-1} * r` (where `r` is the new periodic interest rate), and the principal portion is the remaining amount: `Principal_i = PMT - Interest_i`.
- **Final Installment $N$**: The final installment absorbs the remaining outstanding principal. The principal component is set to `Outstanding_{N-1}`, interest is calculated as `Outstanding_{N-1} * r`, and the final PMT is `Principal_N + Interest_N`.

---

### 4.3 Numerical Examples

These examples illustrate schedule projections for both strategies using the following scenario:
- **Remaining Outstanding Principal ($P$)**: Rp 5.000.000,0000
- **Restructured Tenor ($N$)**: 3 months
- **New Annual Interest Rate ($R$)**: 10% (0.10)
- **Interest Type**: `DECLINING_BALANCE`
- **Repayment Period Unit**: `MONTH`
- **Days in Year**: 360 days (fixed)

#### 1. PROPORTIONAL Strategy Worked Example
- **Base Principal (P)**: Rp 5,000,000.0000
- **Periodic Rate (r)**: `0.10 / 12` ≈ 0.0083333333
- **Tenor (N)**: 3 months

Using the annuity PMT formula:
```latex
PMT = (5,000,000 * 0.0083333333) / (1 - (1 + 0.0083333333)^(-3))
    ≈ Rp 1.694.707,5903
```

**Amortization Schedule:**

| Installment | Start Outstanding (Rp) | PMT (Rp) | Interest (Rp) | Principal (Rp) | End Outstanding (Rp) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | 5.000.000,0000 | 1.694.707,5903 | 41.666,6667 | 1.653.040,9236 | 3.346.959,0764 |
| 2 | 3.346.959,0764 | 1.694.707,5903 | 27.891,3256 | 1.666.816,2647 | 1.680.142,8117 |
| 3 | 1.680.142,8117 | 1.694.143,9985 | 14.001,1901 | 1.680.142,8117 | 0,0000 |

*Note on Installment 3:* The principal is clamped exactly to the starting outstanding balance of Rp 1.680.142,8117.

#### 2. LAST_INSTALLMENT Strategy Worked Example
- **Base Principal (P)**: Rp 5,000,000.0000
- **Pre-restructured oldest unpaid PMT**: Rp 648.936,7590
- **Periodic Rate (r)**: `0.10 / 12` ≈ 0.0083333333
- **Tenor (N)**: 3 months

**Amortization Schedule:**

| Installment | Start Outstanding (Rp) | PMT (Rp) | Interest (Rp) | Principal (Rp) | End Outstanding (Rp) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | 5.000.000,0000 | 648.936,7590 | 41.666,6667 | 607.270,0923 | 4.392.729,9077 |
| 2 | 4.392.729,9077 | 648.936,7590 | 36.606,0826 | 612.330,6764 | 3.780.399,2313 |
| 3 | 3.780.399,2313 | 3.811.902,5582 | 31.503,3269 | 3.780.399,2313 | 0,0000 |

---

### 4.4 Restructure Fee Handling

The parameter `restructure_fee_handling` specifies how any restructuring fee charged is incorporated into the account.

#### Mode A: `CAPITALIZE`
The restructure fee is added to the remaining outstanding principal *before* reamortization is calculated.

**Mathematical Sequence of Operations:**
1. **Calculate Adjusted Principal (`P_adj`)**:
   ```latex
   P_adj = P_outstanding + RestructureFee
   ```
2. **Compute New Schedules**: Use `P_adj` as the base principal input for the schedule generation formulas (Annuity PMT or FLAT) over the new tenor `N` and rate `R`:
   ```latex
   PMT = PMT(P_adj, R, N)
   ```
3. **GL Posting**: When `enable_journal_entries = true`, a capitalized fee is posted to the General Ledger as:
   - **Debit (Dr)**: `gl_principal_portfolio_code` (Asset ⬆️)
   - **Credit (Cr)**: `gl_fee_income_code` (Revenue ⬆️)

#### Mode B: `SEPARATE_BILLING`
The restructure fee is not added to the principal balance. Instead, it is billed as a separate, immediate fee obligation.

**Mathematical Sequence of Operations:**
1. **Compute New Schedules**: Use the remaining outstanding principal `P_outstanding` directly as the base principal input for schedule generation:
   ```latex
   PMT = PMT(P_outstanding, R, N)
   ```
2. **Bill Fee**: Increment the `DueFee` balance on the credit account, making it an immediate payable obligation.

---

## 5. Payment Reversal (Chargebacks)

Reversing a payment reverses the allocations applied during `RecordPayment`.

1. **Unwind Allocations**: Decrements `paid_*` amounts and increments `due_*` amounts on schedules or statements by the exact reversed allocation amount.
2. **Rollback States**: Reverts schedules/statements from `PAID` back to `LATE` or `PENDING` if they are no more fully paid.
3. **Reconcile Account Balance**: Increases `eod_balance_principal` by the reversed principal amount.
4. **Recalculate Account State**: Re-runs late detection. If arrears are restored, transitions the account state back to `IN_ARREARS`.
5. **Double-Entry reversal**: Appends a `REVERSAL` transaction entry to the ledger. Financial history is preserved (append-only ledger).

---

## 6. Double-Entry Accounting Matrix

Every financial event creates balanced double-entry accounting lines in the ledger if `enable_journal_entries = true`.

| Event Type | Debit (Dr) | Credit (Cr) |
| :--- | :--- | :--- |
| **Drawdown Settlement** | `PRINCIPAL_PORTFOLIO` (Asset) | `CASH_ACCOUNT` (Asset) |
| **Payment Principal** | `CASH_ACCOUNT` (Asset) | `PRINCIPAL_PORTFOLIO` (Asset) |
| **Payment Interest** | `CASH_ACCOUNT` (Asset) | `INTEREST_RECEIVABLE` (Asset) |
| **Daily Interest Accrual** | `INTEREST_RECEIVABLE` (Asset) | `INTEREST_INCOME` (Revenue) |
| **Payment Penalty** | `CASH_ACCOUNT` (Asset) | `PENALTY_INCOME` (Revenue) |
| **Payment Fee** | `CASH_ACCOUNT` (Asset) | `FEE_INCOME` (Revenue) |
| **Capitalized Restructure Fee** | `PRINCIPAL_PORTFOLIO` (Asset) | `FEE_INCOME` (Revenue) |
| **Write-Off (Bad Debt)** | `BAD_DEBT_EXPENSE` (Expense) | `PRINCIPAL_PORTFOLIO` (Asset) |
| **Write-Off of recognised interest** | `BAD_DEBT_EXPENSE` (Expense) | `INTEREST_RECEIVABLE` (Asset) |
| **Payment Reversal** | `PRINCIPAL_PORTFOLIO` / `INTEREST_RECEIVABLE` | `CASH_ACCOUNT` (Asset) |

---

## 7. See Also

- [GL Mapping Guide](../guides/gl-mapping.md) — General Ledger mapping configuration and event matrix
- [Product Configuration](../reference/product-configuration.md) — Full field reference for product parameters
- [State Machines](./state-machines.md) — State transition diagrams for accounts, schedules, and payments
- [ERD & Sequences](./erd.md) — Entity Relationship Diagram and core transaction sequences
