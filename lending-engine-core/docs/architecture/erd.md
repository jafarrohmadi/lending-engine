# Entity Relationship Diagram & Sequences

This document provides the visual diagrams (ERD and Sequence diagrams) representing the database schema and transaction flows of the Core Lending Engine in `lending-engine-core`.

---

## 📐 Entity Relationship Diagram

```mermaid
erDiagram
    companies {
        string id PK
        string name
        string status "ACTIVE, INACTIVE, SUSPENDED"
        timestamp created_at
    }

    credit_products {
        string id PK
        string company_id FK
        string name
        string repayment_structure "INSTALLMENT_BASED, STATEMENT_BASED, BULLET_REPAYMENT"
        string currency_code "3 chars"
        string min_loan_amount
        string max_loan_amount
        int min_tenor
        int max_tenor
        int max_restructure_count
        string interest_rate
        string interest_type "FLAT, DECLINING_BALANCE"
        string days_in_year "360, 365, ACTUAL"
        int repayment_number_of_installments
        string repayment_period_unit "DAYS, WEEKS, MONTHS"
        string penalty_rate
        string repayment_allocation_order
        string processing_fee_value
        string processing_fee_type "FLAT, PERCENTAGE"
        string processing_fee_frequency "ONE_TIME, MONTHLY, PER_TRANSACTION"
        string minimum_payment_percentage
        string overpayment_handling "ADVANCE_PAYMENT, PRINCIPAL_REDUCTION"
        string reamortization_strategy "PROPORTIONAL, LAST_INSTALLMENT"
        string restructure_fee_handling "CAPITALIZE, SEPARATE_BILLING"
        string account_direction "LENDING, DEPOSIT"
        string penalty_booking_type "REVENUE, CHARITY"
        bool enable_interest_penalty_cap
        string interest_penalty_cap_percentage
        int arrears_tolerance_period
        int default_dpd_threshold
        int statement_due_days
        bool enable_journal_entries
        bool is_simulation
        string gl_cash_account_code
        string gl_principal_portfolio_code
        string gl_interest_receivable_code
        string gl_interest_income_code
        string gl_penalty_income_code
        string gl_fee_income_code
        string gl_bad_debt_expense_code
        string gl_advance_payment_code
        timestamp created_at
        timestamp updated_at
    }

    credit_accounts {
        string id PK
        string company_id FK
        string product_version_id FK
        string user_id
        string state "PENDING, ACTIVE, IN_ARREARS, DEFAULT, FROZEN, WRITE_OFF, CLOSED"
        string currency_code
        string credit_limit
        string original_principal
        string eod_balance_principal
        string reserved_amount
        string advance_payment_balance
        int days_past_due
        int days_past_due_max
        int days_in_arrears
        int days_in_arrears_max
        int restructure_count
        timestamp next_due_date
        timestamp last_update_eod_balance_principal
        timestamp eod_balance_principal_last_processed_transaction
        timestamp last_set_to_arrears_date
        timestamp last_interest_applied_date
        timestamp last_penalty_applied_date
        timestamp last_account_appraisal_date
        string due_principal
        string due_interest
        string due_penalty
        string due_fee
        string paid_principal
        string paid_interest
        string paid_penalty
        string paid_fee
        json metadata
        string repayment_structure
        int repayment_number_of_installments
        string repayment_period_unit
        string interest_rate
        string interest_type
        string days_in_year
        string penalty_rate
        string repayment_allocation_order
        string overpayment_handling
        int billing_cycle_date
        int max_restructure_count
        string reamortization_strategy
        string restructure_fee_handling
        bool enable_interest_penalty_cap
        string interest_penalty_cap_percentage
        int arrears_tolerance_period
        int default_dpd_threshold
        int statement_due_days
        bool enable_journal_entries
        string account_direction
        string penalty_booking_type
        string gl_cash_account_code
        string gl_principal_portfolio_code
        string gl_interest_receivable_code
        string gl_interest_income_code
        string gl_penalty_income_code
        string gl_fee_income_code
        string gl_bad_debt_expense_code
        string gl_advance_payment_code
    }

    installment_schedules {
        string id PK
        string company_id FK
        string account_id FK
        int installment_number
        timestamp due_date
        timestamp original_due_date
        timestamp start_date
        string state "PENDING, LATE, PAID, RESTRUCTURED"
        string expected_principal_amount
        string expected_interest_amount
        string expected_fee_amount
        string expected_penalty_amount
        string due_principal_amount
        string due_interest_amount
        string due_fee_amount
        string due_penalty_amount
        string paid_principal_amount
        string paid_interest_amount
        string paid_fee_amount
        string paid_penalty_amount
        int days_past_due
        timestamp last_penalty_applied_date
        timestamp last_interest_applied_date
        timestamp repaid_date
    }

    billing_statements {
        string id PK
        string company_id FK
        string account_id FK
        timestamp statement_date
        timestamp due_date
        string state "UNBILLED, ISSUED, PARTIALLY_PAID, PAID, OVERDUE"
        string previous_balance
        string total_transactions
        string total_payments
        string total_fees
        string total_interest
        string total_penalties
        string closing_balance
        string minimum_payment_due
        string due_principal_amount
        string due_interest_amount
        string due_fee_amount
        string due_penalty_amount
        string paid_principal_amount
        string paid_interest_amount
        string paid_fee_amount
        string paid_penalty_amount
        int days_past_due
        timestamp last_penalty_applied_date
    }

    payments {
        string id PK
        string company_id FK
        string account_id FK
        string status "PENDING, COMPLETED, FAILED, REVERSED"
        string amount
        string currency_code
        string idempotency_key
        string payment_method
        string payment_channel
        string external_reference
        json metadata
    }

    credit_transactions {
        string id PK
        string company_id FK
        string account_id FK
        string payment_id FK "Optional"
        string drawdown_id FK "Optional"
        string schedule_id FK "Optional"
        string statement_id FK "Optional"
        string transaction_type "DISBURSEMENT, REPAYMENT_PRINCIPAL, REPAYMENT_INTEREST, REPAYMENT_PENALTY, REPAYMENT_FEE, INTEREST_ACCRUAL, PENALTY_ACCRUAL, FEE_CHARGE, OVERPAYMENT, REVERSAL, WRITE_OFF"
        string entry_type "DEBIT, CREDIT"
        string amount
        string currency_code
        string description
        timestamp created_at
    }

    journal_entries {
        string id PK
        string company_id FK
        string account_id FK
        string transaction_id FK
        timestamp entry_date
        string description
        timestamp created_at
    }

    journal_lines {
        string id PK
        string entry_id FK
        string gl_account_code
        string entry_type "DEBIT, CREDIT"
        string amount
        timestamp created_at
    }

    outbox_events {
        string id PK
        string company_id FK
        string aggregate_type "ACCOUNT, PAYMENT"
        string aggregate_id
        string event_type "DISBURSEMENT_SUCCESS, PAYMENT_RECEIVED, LOAN_CLOSED, STATEMENT_ISSUED, ACCOUNT_IN_ARREARS, ACCOUNT_DEFAULTED, ACCOUNT_WRITTEN_OFF, ACCOUNT_RESTRUCTURED, PAYMENT_REVERSED"
        json payload
        string status "PENDING, COMPLETED, FAILED"
        int retry_count
        timestamp next_retry_at
    }

    funding_sources {
        string id PK
        string company_id FK
        string name
        string type "BANK, INSTITUTIONAL, PEER_TO_PEER"
        string currency_code
        string total_facility_limit
        string utilized_facility
        timestamp created_at
        timestamp updated_at
    }

    funding_allocations {
        string id PK
        string company_id FK
        string funding_source_id FK
        string account_id FK
        string allocation_percentage
        string allocated_amount
        string status "ACTIVE, CANCELLED"
        timestamp created_at
        timestamp updated_at
    }

    companies ||--o{ credit_products : "has many"
    companies ||--o{ credit_accounts : "has many"
    companies ||--o{ funding_sources : "has many"
    companies ||--o{ funding_allocations : "has many"
    credit_products ||--o{ credit_accounts : "templated by"
    credit_accounts ||--o{ installment_schedules : "has schedules"
    credit_accounts ||--o{ billing_statements : "has statements"
    credit_accounts ||--o{ payments : "has payments"
    credit_accounts ||--o{ credit_transactions : "has transactions"
    payments ||--o{ credit_transactions : "generates allocations"
    credit_accounts ||--o{ outbox_events : "emits events"
    credit_transactions ||--o| journal_entries : "posts"
    journal_entries ||--o{ journal_lines : "contains"
    funding_sources ||--o{ funding_allocations : "funds"
    credit_accounts ||--o{ funding_allocations : "allocated to"
```

---

## 🔄 Core Sequences

### 1. Record Repayment (Waterfall Allocation)

This sequence describes how repayments are applied to accounts and their schedules/statements under a pessimistic database lock.

```mermaid
sequenceDiagram
    autonumber
    participant Client
    participant API as REST API
    participant UC as RecordPaymentUsecase
    participant DB as Database (PostgreSQL Tx)
    participant Outbox as Transactional Outbox

    Client->>API: POST /api/v1/credit-accounts/{id}/payments (Amount)
    Note over API: Map RecordPaymentRequest to RecordPaymentCommand DTO
    API->>UC: RecordPayment(ctx, command)
    
    Note over UC,DB: Start DB Transaction
    UC->>DB: SELECT * FROM credit_accounts WHERE id=? FOR UPDATE (Pessimistic Lock)
    DB-->>UC: Row Locked
    
    alt RepaymentStructure == "INSTALLMENT_BASED"
        UC->>DB: SELECT * FROM installment_schedules WHERE account_id=? AND state != 'PAID' ORDER BY due_date ASC
        UC->>UC: Allocate FIFO (Penalty -> Fee -> Interest -> Principal)
        UC->>DB: UPDATE installment_schedules (set paid/due amounts & status)
    else RepaymentStructure == "STATEMENT_BASED"
        UC->>DB: SELECT * FROM billing_statements WHERE account_id=? AND state != 'PAID' ORDER BY due_date ASC
        UC->>UC: Allocate FIFO (Penalty -> Fee -> Interest -> Principal)
        UC->>DB: UPDATE billing_statements (set paid/due amounts & status)
    end
    
    alt Overpayment exists
        alt OverpaymentHandling == "ADVANCE_PAYMENT"
            UC->>DB: UPDATE credit_accounts SET advance_payment_balance += remaining
        else OverpaymentHandling == "PRINCIPAL_REDUCTION"
            UC->>DB: UPDATE credit_accounts SET eod_balance_principal -= remaining
        end
    end
    
    UC->>DB: INSERT credit_transactions (allocation entries)
    UC->>DB: UPDATE funding_allocations & funding_sources (release utilized facility/allocated principal)
    UC->>DB: UPDATE credit_accounts (Sync due_* and paid_* fields)
    UC->>DB: INSERT outbox_events (PAYMENT_RECEIVED, status=PENDING)
    
    Note over UC,DB: Commit DB Transaction
    UC-->>API: PaymentResponse
    API-->>Client: 200 OK
```

---

### 2. End of Day Batch Processing

EOD handles interest/penalty accruals, billing statement generation, late detection, and auto write-offs.

```mermaid
sequenceDiagram
    autonumber
    participant Scheduler as Cron Job
    participant UC as CalculateEODUsecase
    participant DB as Database (PostgreSQL Tx)

    Scheduler->>UC: Execute(now)
    UC->>DB: SELECT * FROM credit_accounts WHERE state IN ('ACTIVE', 'IN_ARREARS', 'DEFAULT', 'FROZEN')
    DB-->>UC: Accounts List

    loop For Each Account
        Note over UC,DB: Start DB Transaction (FOR UPDATE)
        UC->>DB: SELECT * FROM credit_accounts WHERE id=? FOR UPDATE
        UC->>DB: SELECT * FROM credit_transactions WHERE account_id=? (Unprocessed Watermark)
        
        UC->>UC: UpdateEodBalance() - sum disbursements (+) and repayment_principals (-)
        
        alt STATEMENT_BASED and today == Cut-off
            UC->>UC: GenerateBillingStatement()
            UC->>DB: INSERT billing_statements (ISSUED)
            UC->>DB: INSERT outbox_events (STATEMENT_ISSUED)
        end
        
        Note over UC: Late Detection & Arrears Tolerance Check
        UC->>UC: Update Schedule/Statement Status (PENDING -> LATE/OVERDUE)
        UC->>UC: Calculate Schedule DPD: max(0, CurrentDate - DueDate)
        UC->>UC: Calculate Account Max DPD: max(schedule.days_past_due)
        
        alt Account state is ACTIVE or IN_ARREARS
            alt Account Max DPD > arrears_tolerance_period
                UC->>UC: Set Account state = IN_ARREARS
                UC->>DB: INSERT outbox_events (ACCOUNT_IN_ARREARS)
            else Account Max DPD <= arrears_tolerance_period
                UC->>UC: Keep Account state = ACTIVE
            end
        end

        alt Account state is NOT ('DEFAULT', 'FROZEN')
            UC->>UC: AccrueInterest() & AccruePenalty() (starts immediately for LATE schedules)
            UC->>DB: UPDATE schedules/statements & INSERT accrual credit_transactions
        end
        
        alt CheckForDefault() → DPD > default_dpd_threshold (runs only if state not in CLOSED, PENDING, FROZEN)
            UC->>UC: Set state = DEFAULT
            UC->>DB: INSERT outbox_events (ACCOUNT_DEFAULTED)
        end
        
        alt CheckForWriteOff() → state == DEFAULT AND DaysPastDue >= default_dpd_threshold + 180
            UC->>UC: Set state = WRITE_OFF
            UC->>DB: INSERT write-off transaction & outbox event (ACCOUNT_WRITTEN_OFF)
        end

        UC->>DB: UPDATE credit_accounts (with new balances/watermark)
        Note over UC,DB: Commit DB Transaction
    end
    UC-->>Scheduler: EOD Batch Completed
```

---

### 3. Payment Reversal (Chargeback / Dispute)

```mermaid
sequenceDiagram
    autonumber
    participant Admin
    participant API as REST API
    participant UC as ReversePaymentUsecase
    participant DB as Database (PostgreSQL Tx)

    Admin->>API: POST /api/v1/payments/{id}/reverse
    Note over API: Map ReversePaymentRequest to ReversePaymentCommand DTO
    API->>UC: ReversePayment(ctx, command)
    
    Note over UC,DB: Start DB Transaction
    UC->>DB: SELECT * FROM payments WHERE id = ? FOR UPDATE
    UC->>DB: SELECT * FROM credit_accounts WHERE id = payment.account_id FOR UPDATE
    UC->>DB: SELECT * FROM credit_transactions WHERE payment_id = paymentId (original allocations)
    
    alt RepaymentStructure == "INSTALLMENT_BASED"
        UC->>DB: SELECT * FROM installment_schedules WHERE account_id = ?
        UC->>UC: Unwind allocation from schedules (restore due, decrease paid)
        UC->>DB: UPDATE installment_schedules
    else RepaymentStructure == "STATEMENT_BASED"
        UC->>DB: SELECT * FROM billing_statements WHERE account_id = ?
        UC->>UC: Unwind allocation from statements (restore due, decrease paid)
        UC->>DB: UPDATE billing_statements
    end
    
    UC->>DB: INSERT credit_transactions (type=REVERSAL, entry=DEBIT)
    UC->>DB: UPDATE funding_allocations & funding_sources (re-allocate principal/re-increment utilized facility)
    UC->>DB: UPDATE payments SET status='REVERSED'
    UC->>DB: UPDATE credit_accounts SET eod_balance_principal += reversed_principal
    UC->>DB: UPDATE credit_accounts (sync due_* and transition to IN_ARREARS if overdue)
    UC->>DB: INSERT outbox_events (PAYMENT_REVERSED)
    
    Note over UC,DB: Commit DB Transaction
    UC-->>API: Success Response
    API-->>Admin: 200 OK
```
