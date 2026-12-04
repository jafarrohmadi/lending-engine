# Product Configuration Reference

This reference documents every field accepted by `POST /api/v1/products`. A credit product acts as an immutable template that is snapshot-copied onto each `credit_account` at origination time — changes made to the product after origination do not affect existing accounts.

Fields are organized by repayment structure type. **Common Fields** apply to all three structures. The `INSTALLMENT_BASED`, `BULLET_REPAYMENT`, and `STATEMENT_BASED` sections list the fields that are specific to or take on special significance for each structure.

> **Note:** The `company_id` is extracted from the `X-Company-Id` HTTP header and is not included in the request body.

---

## 🗂️ 1. Common Fields

These fields are accepted regardless of `repayment_structure`.

| Field | Type | Required | Valid Values / Constraints | Default |
|---|---|---|---|---|
| `name` | `string` | Yes | Non-empty; max 255 chars | — |
| `repayment_structure` | `string (enum)` | Yes | `INSTALLMENT_BASED`, `BULLET_REPAYMENT`, `STATEMENT_BASED` | — |
| `currency_code` | `string` | Yes | ISO 4217, exactly 3 chars (e.g., `"IDR"`, `"USD"`) | — |
| `min_loan_amount` | `string (decimal)` | Yes | Minimum principal amount for accounts using this product | — |
| `max_loan_amount` | `string (decimal)` | Yes | Maximum principal amount for accounts using this product | — |
| `min_tenor` | `integer` | Yes | Minimum number of installments (≥ 1) | — |
| `max_tenor` | `integer` | Yes | Maximum number of installments (≥ 1) | — |
| `interest_type` | `string (enum)` | Yes | `FLAT`, `DECLINING_BALANCE` | — |
| `interest_rate` | `string (decimal)` | Yes | Non-negative; e.g., `"0.01"` = 1% per period | — |
| `penalty_rate` | `string (decimal)` | No | Non-negative; daily rate applied on overdue principal | `"0.00"` |
| `days_in_year` | `string` | No | Number of days used for annualized interest calculation (e.g., `"360"` or `"365"`) | — |
| `overpayment_handling` | `string (enum)` | No | `ADVANCE_PAYMENT`, `PRINCIPAL_REDUCTION` | `"ADVANCE_PAYMENT"` |
| `repayment_allocation_order` | `string` | No | Comma-separated string containing exactly 4 tokens; must contain `PENALTY`, `FEE`, `INTEREST`, `PRINCIPAL` each exactly once | `"PENALTY,FEE,INTEREST,PRINCIPAL"` |
| `default_dpd_threshold` | `integer` | No | Positive integer; number of Days Past Due before account transitions to `DEFAULT` | `30` |
| `arrears_tolerance_period` | `integer` | No | Number of days tolerance before marking account as `IN_ARREARS` | `0` |
| `max_restructure_count` | `integer` | No | Maximum number of times an account can be restructured. See note below. | `0` |
| `enable_journal_entries` | `boolean` | No | `true` to generate double-entry journal lines; `false` disables journaling | `true` |
| `enable_interest_penalty_cap` | `boolean` | No | `true` to enforce an upper cap on total accrued interest + penalty | `false` |
| `interest_penalty_cap_percentage` | `string (decimal)` | No | Required when `enable_interest_penalty_cap` is `true`; percentage of original principal (e.g., `"1.00"` = 100%) | `null` |
| `account_direction` | `string (enum)` | No | `LENDING`, `DEPOSIT` | `"LENDING"` |
| `penalty_booking_type` | `string (enum)` | No | `REVENUE`, `CHARITY` — determines how penalty income is booked in GL | `"REVENUE"` |

> [!NOTE]
> **max_restructure_count Rules & Lifecycle**:
> 1. **Snapshot Copied at Origination**: Like other product terms, `max_restructure_count` is snapshot-copied onto the `credit_account` when it is originated. Subsequent updates to this limit in the product template do not affect active accounts.
> 2. **Default Value (0) Semantics**: A value of `0` indicates that restructuring is disabled for the account. Restructuring attempts will be rejected.


---

## 📋 2. INSTALLMENT_BASED Fields

Use `repayment_structure: "INSTALLMENT_BASED"` for products with a fixed number of periodic installments — term loans, KPR/mortgages, and similar amortizing products.

| Field | Type | Required | Valid Values / Constraints | Default |
|---|---|---|---|---|
| `repayment_number_of_installments` | `integer` | Yes | Positive integer; e.g., `12` for a 12-month loan, up to `360` for a 30-year mortgage | — |
| `repayment_period_unit` | `string (enum)` | Yes | `DAYS`, `WEEKS`, `MONTHS`. `YEARS` and an empty value are rejected with 422, because due dates cannot move by years | — |
| `reamortization_strategy` | `string (enum)` | No | `PROPORTIONAL` (reschedule remaining installments proportionally), `LAST_INSTALLMENT` (adjust the last installment to absorb remaining balance) | `"PROPORTIONAL"` |
| `restructure_fee_handling` | `string (enum)` | No | `CAPITALIZE` (add fee to principal), `SEPARATE_BILLING` (bill fee separately) | `"CAPITALIZE"` |

> [!NOTE]
> **Implementation Note:**
> - `reamortization_strategy = "LAST_INSTALLMENT"` is not currently implemented in the `lending-engine-core` calculation engine. Only `PROPORTIONAL` is supported.
> - `restructure_fee_handling` (`CAPITALIZE` and `SEPARATE_BILLING` modes) is not currently implemented.
>
> **Note:** For long-tenor products (KPR / mortgage), `repayment_number_of_installments` is typically set between `120` (10 years) and `360` (30 years) and `repayment_period_unit` is set to `MONTHS`.

---

## 🚀 3. BULLET_REPAYMENT Fields

Use `repayment_structure: "BULLET_REPAYMENT"` for products with a single maturity payment — BNPL, paylater, or any bullet-style loan.

| Field | Type | Required | Valid Values / Constraints | Default |
|---|---|---|---|---|
| `repayment_number_of_installments` | `integer` | Yes | Must be `1`; BULLET_REPAYMENT always has exactly one schedule | — |
| `repayment_period_unit` | `string (enum)` | Yes | `DAYS`, `WEEKS`, `MONTHS`; use `DAYS` for short-cycle BNPL (e.g., 30 days) | — |

> **Note:** Because there is only one schedule, `overpayment_handling: "PRINCIPAL_REDUCTION"` is commonly preferred — excess payment is applied directly to reduce the outstanding balance rather than being reserved for a non-existent future schedule.

---

## 💳 4. STATEMENT_BASED Fields

Use `repayment_structure: "STATEMENT_BASED"` for revolving credit products — VCC (Virtual Credit Card), credit cards, and any statement-billing product.

| Field | Type | Required | Valid Values / Constraints | Default |
|---|---|---|---|---|
| `billing_cut_off_day` | `integer` | Yes | Day of month (1–28) when the monthly billing statement is generated | — |
| `statement_due_days` | `integer` | Yes | Number of days after the statement date by which payment is due; e.g., `15` | `15` |
| `minimum_payment_percentage` | `string (decimal)` | Yes | Fraction of total amount due required as minimum payment; e.g., `"0.10"` = 10%. Must be in [0, 1] (422 otherwise). Copied to each account at origination; unset or `0` means 10%. | — |

> **Note:** Unlike INSTALLMENT_BASED, no repayment schedule is pre-generated at disbursement. Schedules are created dynamically when billing statements are cut. The account remains open and revolving even when the outstanding balance reaches zero.

---

## 💰 5. Fee Configuration

Processing fees are configured using three separate fields that control the fee amount, calculation method, and when it is charged.

| Field | Type | Required | Valid Values / Constraints | Default |
|---|---|---|---|---|
| `processing_fee_value` | `string (decimal)` | No | Non-negative; the fee amount or percentage value | `"0.00"` |
| `processing_fee_type` | `string (enum)` | No | `FLAT` (fixed amount), `PERCENTAGE` (calculated as % of principal) | `"FLAT"` |
| `processing_fee_frequency` | `string (enum)` | No | `ONE_TIME` (charged once at origination), `MONTHLY` (recurring each period), `PER_TRANSACTION` (charged per drawdown) | `"ONE_TIME"` |

---

## 🔄 6. Allocation & Overpayment

### `repayment_allocation_order`

Controls the waterfall order in which incoming payments are distributed across charge types within each schedule.

**Rules:**
- Must be a comma-separated string containing exactly **4 tokens**, each appearing **exactly once**.
- Valid tokens: `PENALTY`, `FEE`, `INTEREST`, `PRINCIPAL`
- If omitted, the default `"PENALTY,FEE,INTEREST,PRINCIPAL"` is used, matching the Indonesian OJK standard allocation order.

**Token meanings:**

| Token | Description |
|---|---|
| `PENALTY` | Late payment penalties accrued due to overdue DPD |
| `FEE` | Flat fees such as late payment fee or processing fee components |
| `INTEREST` | Accrued or scheduled interest on outstanding principal |
| `PRINCIPAL` | Outstanding loan principal balance |

**Example:** `"PENALTY,FEE,INTEREST,PRINCIPAL"` means penalties are cleared first, then fees, then interest, and finally principal — ensuring that penalty obligations cannot be avoided by directing all payment to principal.

### `overpayment_handling`

Defines what happens when a payment exceeds the total scheduled obligation:

| Value | Behavior |
|---|---|
| `ADVANCE_PAYMENT` | Excess is stored in `advance_payment_balance` and applied to the next due schedule automatically |
| `PRINCIPAL_REDUCTION` | Excess is applied immediately to reduce `eod_balance_principal`, reducing future interest accrual |

---

## 🛡️ 7. Cap Configuration

### OJK 100% Interest + Penalty Cap

Indonesian OJK (Otoritas Jasa Keuangan) regulations mandate that total accumulated interest and penalty charges on a loan cannot exceed 100% of the original principal disbursed. `lending-engine-core` enforces this via the following two fields:

| Field | Type | Required | Valid Values / Constraints | Default |
|---|---|---|---|---|
| `enable_interest_penalty_cap` | `boolean` | No | Set to `true` to activate the cap; `false` disables enforcement. Covers scheduled installment interest too: at disbursement and restructure the interest is trimmed from the last installments so the schedule fits the cap, and penalty accrual counts the whole scheduled interest | `false` |
| `interest_penalty_cap_percentage` | `string (decimal)` | Conditional | Required when `enable_interest_penalty_cap` is `true`; expressed as a fraction of original principal (e.g., `"1.00"` = 100%); must be positive | `null` |

**Enforcement behavior:** When `enable_interest_penalty_cap` is `true` and the sum of all accrued interest and penalty charges reaches `original_principal × interest_penalty_cap_percentage`, the engine stops accruing further interest and penalty charges for that account. The cap is evaluated during each EOD cycle.

**Example (OJK-compliant):**

```json
{
  "enable_interest_penalty_cap": true,
  "interest_penalty_cap_percentage": "1.00"
}
```

This ensures that a borrower can never owe more than `2 × original_principal` (principal + 100% of principal in interest/penalties).

---

## 📝 8. Examples

### Example 1: 12-Month Term Loan (INSTALLMENT_BASED)

A standard consumer term loan with 12 monthly installments, declining balance interest, OJK cap enforcement, and default waterfall allocation.

```json
{
  "name": "Consumer Term Loan — 12 Months",
  "repayment_structure": "INSTALLMENT_BASED",
  "currency_code": "IDR",
  "min_loan_amount": "1000000.00",
  "max_loan_amount": "100000000.00",
  "min_tenor": 3,
  "max_tenor": 36,
  "interest_type": "DECLINING_BALANCE",
  "interest_rate": "0.015",
  "penalty_rate": "0.001",
  "processing_fee_value": "100000.00",
  "processing_fee_type": "FLAT",
  "processing_fee_frequency": "ONE_TIME",
  "repayment_number_of_installments": 12,
  "repayment_period_unit": "MONTHS",
  "reamortization_strategy": "PROPORTIONAL",
  "overpayment_handling": "ADVANCE_PAYMENT",
  "repayment_allocation_order": "PENALTY,FEE,INTEREST,PRINCIPAL",
  "default_dpd_threshold": 30,
  "enable_journal_entries": true,
  "enable_interest_penalty_cap": true,
  "interest_penalty_cap_percentage": "1.00"
}
```

### Example 2: 30-Day BNPL (BULLET_REPAYMENT)

A buy-now-pay-later product with a single 30-day maturity payment and principal-reduction overpayment handling.

```json
{
  "name": "BNPL — 30 Day Paylater",
  "repayment_structure": "BULLET_REPAYMENT",
  "currency_code": "IDR",
  "min_loan_amount": "50000.00",
  "max_loan_amount": "5000000.00",
  "min_tenor": 1,
  "max_tenor": 1,
  "interest_type": "FLAT",
  "interest_rate": "0.03",
  "penalty_rate": "0.002",
  "processing_fee_value": "0.00",
  "processing_fee_type": "FLAT",
  "processing_fee_frequency": "ONE_TIME",
  "repayment_number_of_installments": 1,
  "repayment_period_unit": "DAYS",
  "overpayment_handling": "PRINCIPAL_REDUCTION",
  "repayment_allocation_order": "PENALTY,FEE,INTEREST,PRINCIPAL",
  "default_dpd_threshold": 30,
  "enable_journal_entries": true,
  "enable_interest_penalty_cap": true,
  "interest_penalty_cap_percentage": "1.00"
}
```

### Example 3: Virtual Credit Card with Monthly Billing (STATEMENT_BASED)

A revolving VCC product with a 25th-of-month billing cut-off, 20-day payment window, and 10% minimum payment requirement.

```json
{
  "name": "VCC — Standard Credit Card",
  "repayment_structure": "STATEMENT_BASED",
  "currency_code": "IDR",
  "min_loan_amount": "0.00",
  "max_loan_amount": "50000000.00",
  "min_tenor": 1,
  "max_tenor": 999,
  "interest_type": "DECLINING_BALANCE",
  "interest_rate": "0.025",
  "penalty_rate": "0.001",
  "processing_fee_value": "0.00",
  "processing_fee_type": "FLAT",
  "processing_fee_frequency": "ONE_TIME",
  "billing_cut_off_day": 25,
  "statement_due_days": 15,
  "minimum_payment_percentage": "0.10",
  "overpayment_handling": "ADVANCE_PAYMENT",
  "repayment_allocation_order": "PENALTY,FEE,INTEREST,PRINCIPAL",
  "default_dpd_threshold": 30,
  "enable_journal_entries": true,
  "enable_interest_penalty_cap": false
}
```

---

## 👀 See Also

- [KPR / Mortgage Guide](../guides/kpr-mortgage.md) — Long-tenor INSTALLMENT_BASED product configuration in practice
- [BNPL Guide](../guides/bnpl.md) — BULLET_REPAYMENT product walkthrough with repayment and late fee flows
- [VCC Guide](../guides/vcc.md) — STATEMENT_BASED revolving credit walkthrough with billing cycle details
- [Term Loan Guide](../guides/term-loan.md) — Standard INSTALLMENT_BASED integration guide
