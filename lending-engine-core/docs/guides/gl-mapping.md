# General Ledger Mapping Configuration Guide

This guide explains how `lending-engine-core` maps financial events to General Ledger (GL) accounts for automated double-entry journal creation and reporting.

---

## 🏗️ 1. Concept

Financial core engines must maintain an audit-ready audit trail. `lending-engine-core` accomplishes this via a built-in double-entry ledger that records every principal disburse, fee charge, interest accrual, penalty assessment, write-off, and payment.

Each ledger transaction generates a balanced set of debits and credits called **Journal Lines** grouped inside a **Journal Entry**. The destination accounts for these postings are determined dynamically using the **GL Mapping Configuration** configured on the tenant and credit product levels. This mechanism allows you to connect `lending-engine-core` directly to external ERPs or accounting software.

---

## 🛠️ 2. Configuration Fields

Tenant and product templates allow you to define the target GL account codes for all supported transaction types. These codes represent strings in your Chart of Accounts (e.g. `"1001-CASH"`, `"4001-INTEREST"`).

The following configuration parameters control GL behavior:

| Parameter | Type | Scope | Description |
| :--- | :--- | :--- | :--- |
| `enable_journal_entries` | `boolean` | Product | Set to `true` to generate double-entry records. If `false`, no journal lines are written. |
| `gl_cash_account_code` | `string` | Tenant/Product | Asset account representing liquid cash/bank funds. |
| `gl_principal_portfolio_code` | `string` | Tenant/Product | Asset account representing the outstanding principal receivables. |
| `gl_interest_receivable_code` | `string` | Tenant/Product | Asset account representing interest accrued but not yet paid. |
| `gl_interest_income_code` | `string` | Tenant/Product | Revenue account representing interest earned. |
| `gl_penalty_income_code` | `string` | Tenant/Product | Revenue account representing late fees and penalty charges collected. |
| `gl_fee_income_code` | `string` | Tenant/Product | Revenue account representing administrative and processing fees collected. |
| `gl_bad_debt_expense_code` | `string` | Tenant/Product | Expense account representing losses from written-off or defaulted loans. |

---

## 📊 3. Event Matrix

The lending engine automatically triggers double-entry postings when key lifecycle events occur. The table below documents the 7 double-entry event types from the business rules, along with their respective Debits and Credits:

| Event Type | Debit Account (Increase/Decrease) | Credit Account (Increase/Decrease) | Semantic Meaning |
| :--- | :--- | :--- | :--- |
| **Drawdown Settlement** | `gl_principal_portfolio_code` (Asset ⬆️) | `gl_cash_account_code` (Asset ⬇️) | Disbursing or settling principal funds to the borrower |
| **Payment Principal** | `gl_cash_account_code` (Asset ⬆️) | `gl_principal_portfolio_code` (Asset ⬇️) | Receiving cash to satisfy outstanding principal |
| **Payment Interest** | `gl_cash_account_code` (Asset ⬆️) | `gl_interest_receivable_code` (Asset ⬇️) | Receiving cash to satisfy interest obligations |
| **Daily Interest Accrual** | `gl_interest_receivable_code` (Asset ⬆️) | `gl_interest_income_code` (Revenue ⬆️) | Accruing earned interest based on daily balances |
| **Payment Penalty** | `gl_cash_account_code` (Asset ⬆️) | `gl_penalty_income_code` (Revenue ⬆️) | Receiving cash to satisfy penalty charges |
| **Payment Fee** | `gl_cash_account_code` (Asset ⬆️) | `gl_fee_income_code` (Revenue ⬆️) | Receiving cash to satisfy flat processing or late fees |
| **Write-Off (Bad Debt)** | `gl_bad_debt_expense_code` (Expense ⬆️) | `gl_principal_portfolio_code` (Asset ⬇️) | Writing off uncollectible principal to expense |
| **Payment Reversal** | `gl_principal_portfolio_code` (Asset ⬆️) / `gl_interest_receivable_code` (Asset ⬆️) | `gl_cash_account_code` (Asset ⬇️) | Reversing a payment and restoring outstanding receivables |

---

## 📝 4. Example Configuration

Here is an example JSON request payload to define a credit product with GL account codes mapping to a typical Chart of Accounts:

```json
{
  "name": "Standard Term Loan with GL Mapping",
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
  "enable_journal_entries": true,
  "gl_cash_account_code": "1001-CASH",
  "gl_principal_portfolio_code": "1201-PRINCIPAL-RECEIVABLE",
  "gl_interest_receivable_code": "1202-INTEREST-RECEIVABLE",
  "gl_interest_income_code": "4001-INTEREST-INCOME",
  "gl_penalty_income_code": "4002-PENALTY-INCOME",
  "gl_fee_income_code": "4003-FEE-INCOME",
  "gl_bad_debt_expense_code": "5001-BAD-DEBT-EXPENSE"
}
```

---

## 🔍 5. Querying Journal Entries

You can query journal entries generated by the engine using the journal-entries endpoint. This is typically used to sync ledger records with your downstream accounting databases.

```bash
curl -X GET "http://localhost:8080/api/v1/journal-entries?company_id=893cfa2a-d04b-4b1f-9da8-1f1c7f55b9e0&account_id=account-uuid-123&from_date=2026-01-01&to_date=2026-01-31" \
  -H "X-Company-Id: 893cfa2a-d04b-4b1f-9da8-1f1c7f55b9e0" \
  -H "X-Idempotency-Key: query-journal-01"
```

**Query Parameters:**
*   `company_id` (string UUID, required): Scopes the query to a specific tenant.
*   `account_id` (string UUID, optional): Filters journal entries by a specific credit account.
*   `from_date` (string YYYY-MM-DD, optional): Limits search to entries posted on or after this date.
*   `to_date` (string YYYY-MM-DD, optional): Limits search to entries posted on or before this date.

---

## 📴 6. Disabling Journaling

If `enable_journal_entries` is set to `false` on a credit product:
1. The engine executes payment allocations, balance calculations, and state machine changes normally.
2. The engine **skips the creation** of `journal_entries` and `journal_lines` records for all accounts using this product.
3. This is recommended only for sandboxed testing or where accounting records are kept outside `lending-engine-core` entirely.

---

## 🔗 7. See Also

- [Business Rules & Ledger Mechanics](../architecture/business-rules.md) — Detailed explanation of internal ledger posting behaviors
- [Multi-Tenant Onboarding Guide](./multi-tenant.md) — Setting up company accounts and partitioning ledger data
