CREATE TABLE IF NOT EXISTS companies (
    id VARCHAR(50) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS credit_products (
    id VARCHAR(50) PRIMARY KEY,
    company_id VARCHAR(50) NOT NULL REFERENCES companies(id),
    name VARCHAR(255) NOT NULL,
    repayment_structure VARCHAR(50) NOT NULL,
    currency_code VARCHAR(3) NOT NULL,
    min_loan_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    max_loan_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    min_tenor INT NOT NULL DEFAULT 0,
    max_tenor INT NOT NULL DEFAULT 0,
    max_restructure_count INT NOT NULL DEFAULT 0,
    interest_rate DECIMAL(10, 4) NOT NULL,
    interest_type VARCHAR(50) NOT NULL,
    days_in_year VARCHAR(10) NOT NULL DEFAULT '365',
    repayment_number_of_installments INT NOT NULL,
    repayment_period_unit VARCHAR(50) NOT NULL,
    penalty_rate DECIMAL(10, 4) NOT NULL,
    repayment_allocation_order VARCHAR(255) NOT NULL,
    processing_fee_value DECIMAL(20, 4) NOT NULL DEFAULT 0,
    processing_fee_type VARCHAR(50) NOT NULL,
    processing_fee_frequency VARCHAR(50) NOT NULL,
    minimum_payment_percentage DECIMAL(10, 4) NOT NULL DEFAULT 0,
    overpayment_handling VARCHAR(50) NOT NULL,
    reamortization_strategy VARCHAR(50),
    restructure_fee_handling VARCHAR(50),
    account_direction VARCHAR(50),
    penalty_booking_type VARCHAR(50),
    enable_interest_penalty_cap BOOLEAN NOT NULL DEFAULT false,
    interest_penalty_cap_percentage DECIMAL(10, 4),
    arrears_tolerance_period INT NOT NULL DEFAULT 0,
    default_dpd_threshold INT NOT NULL,
    statement_due_days INT NOT NULL DEFAULT 15,
    enable_journal_entries BOOLEAN NOT NULL DEFAULT true,
    gl_cash_account_code VARCHAR(100),
    gl_principal_portfolio_code VARCHAR(100),
    gl_interest_receivable_code VARCHAR(100),
    gl_interest_income_code VARCHAR(100),
    gl_penalty_income_code VARCHAR(100),
    gl_fee_income_code VARCHAR(100),
    gl_bad_debt_expense_code VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS credit_accounts (
    id VARCHAR(50) PRIMARY KEY,
    company_id VARCHAR(50) NOT NULL REFERENCES companies(id),
    product_version_id VARCHAR(50) NOT NULL REFERENCES credit_products(id),
    user_id VARCHAR(50) NOT NULL,
    state VARCHAR(50) NOT NULL,
    currency_code VARCHAR(3) NOT NULL,
    credit_limit DECIMAL(20, 4) NOT NULL DEFAULT 0,
    original_principal DECIMAL(20, 4) NOT NULL DEFAULT 0,
    eod_balance_principal DECIMAL(20, 4) NOT NULL DEFAULT 0,
    reserved_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    advance_payment_balance DECIMAL(20, 4) NOT NULL DEFAULT 0,
    days_past_due INT NOT NULL DEFAULT 0,
    days_past_due_max INT NOT NULL DEFAULT 0,
    days_in_arrears INT NOT NULL DEFAULT 0,
    days_in_arrears_max INT NOT NULL DEFAULT 0,
    restructure_count INT NOT NULL DEFAULT 0,
    next_due_date TIMESTAMP WITH TIME ZONE,
    last_update_eod_balance_principal TIMESTAMP WITH TIME ZONE,
    eod_balance_principal_last_processed_transaction TIMESTAMP WITH TIME ZONE,
    last_set_to_arrears_date TIMESTAMP WITH TIME ZONE,
    last_interest_applied_date TIMESTAMP WITH TIME ZONE,
    last_penalty_applied_date TIMESTAMP WITH TIME ZONE,
    last_account_appraisal_date TIMESTAMP WITH TIME ZONE,
    due_principal DECIMAL(20, 4) NOT NULL DEFAULT 0,
    due_interest DECIMAL(20, 4) NOT NULL DEFAULT 0,
    due_penalty DECIMAL(20, 4) NOT NULL DEFAULT 0,
    due_fee DECIMAL(20, 4) NOT NULL DEFAULT 0,
    paid_principal DECIMAL(20, 4) NOT NULL DEFAULT 0,
    paid_interest DECIMAL(20, 4) NOT NULL DEFAULT 0,
    paid_penalty DECIMAL(20, 4) NOT NULL DEFAULT 0,
    paid_fee DECIMAL(20, 4) NOT NULL DEFAULT 0,
    metadata JSONB,
    repayment_structure VARCHAR(50) NOT NULL,
    repayment_number_of_installments INT NOT NULL,
    repayment_period_unit VARCHAR(50) NOT NULL,
    interest_rate DECIMAL(10, 4) NOT NULL,
    interest_type VARCHAR(50) NOT NULL,
    days_in_year VARCHAR(10) NOT NULL,
    penalty_rate DECIMAL(10, 4) NOT NULL,
    repayment_allocation_order VARCHAR(255) NOT NULL,
    overpayment_handling VARCHAR(50) NOT NULL,
    billing_cycle_date INT NOT NULL DEFAULT 0,
    max_restructure_count INT NOT NULL DEFAULT 0,
    reamortization_strategy VARCHAR(50),
    restructure_fee_handling VARCHAR(50),
    enable_interest_penalty_cap BOOLEAN NOT NULL DEFAULT false,
    interest_penalty_cap_percentage DECIMAL(10, 4),
    arrears_tolerance_period INT NOT NULL DEFAULT 0,
    default_dpd_threshold INT NOT NULL,
    statement_due_days INT NOT NULL DEFAULT 15,
    enable_journal_entries BOOLEAN NOT NULL DEFAULT true,
    account_direction VARCHAR(50),
    penalty_booking_type VARCHAR(50),
    gl_cash_account_code VARCHAR(100),
    gl_principal_portfolio_code VARCHAR(100),
    gl_interest_receivable_code VARCHAR(100),
    gl_interest_income_code VARCHAR(100),
    gl_penalty_income_code VARCHAR(100),
    gl_fee_income_code VARCHAR(100),
    gl_bad_debt_expense_code VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS installment_schedules (
    id VARCHAR(50) PRIMARY KEY,
    company_id VARCHAR(50) NOT NULL REFERENCES companies(id),
    account_id VARCHAR(50) NOT NULL REFERENCES credit_accounts(id),
    installment_number INT NOT NULL,
    due_date TIMESTAMP WITH TIME ZONE NOT NULL,
    original_due_date TIMESTAMP WITH TIME ZONE NOT NULL,
    start_date TIMESTAMP WITH TIME ZONE NOT NULL,
    state VARCHAR(50) NOT NULL,
    expected_principal_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    expected_interest_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    expected_fee_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    expected_penalty_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    due_principal_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    due_interest_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    due_fee_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    due_penalty_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    paid_principal_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    paid_interest_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    paid_fee_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    paid_penalty_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    days_past_due INT NOT NULL DEFAULT 0,
    last_penalty_applied_date TIMESTAMP WITH TIME ZONE,
    last_interest_applied_date TIMESTAMP WITH TIME ZONE,
    repaid_date TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS billing_statements (
    id VARCHAR(50) PRIMARY KEY,
    company_id VARCHAR(50) NOT NULL REFERENCES companies(id),
    account_id VARCHAR(50) NOT NULL REFERENCES credit_accounts(id),
    statement_date TIMESTAMP WITH TIME ZONE NOT NULL,
    due_date TIMESTAMP WITH TIME ZONE NOT NULL,
    state VARCHAR(50) NOT NULL,
    previous_balance DECIMAL(20, 4) NOT NULL DEFAULT 0,
    total_transactions DECIMAL(20, 4) NOT NULL DEFAULT 0,
    total_payments DECIMAL(20, 4) NOT NULL DEFAULT 0,
    total_fees DECIMAL(20, 4) NOT NULL DEFAULT 0,
    total_interest DECIMAL(20, 4) NOT NULL DEFAULT 0,
    total_penalties DECIMAL(20, 4) NOT NULL DEFAULT 0,
    closing_balance DECIMAL(20, 4) NOT NULL DEFAULT 0,
    minimum_payment_due DECIMAL(20, 4) NOT NULL DEFAULT 0,
    due_principal_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    due_interest_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    due_fee_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    due_penalty_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    paid_principal_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    paid_interest_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    paid_fee_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    paid_penalty_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    days_past_due INT NOT NULL DEFAULT 0,
    last_penalty_applied_date TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS payments (
    id VARCHAR(50) PRIMARY KEY,
    company_id VARCHAR(50) NOT NULL REFERENCES companies(id),
    account_id VARCHAR(50) NOT NULL REFERENCES credit_accounts(id),
    status VARCHAR(50) NOT NULL,
    amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    currency_code VARCHAR(3) NOT NULL,
    idempotency_key VARCHAR(255),
    payment_method VARCHAR(100),
    payment_channel VARCHAR(100),
    external_reference VARCHAR(255),
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS credit_transactions (
    id VARCHAR(50) PRIMARY KEY,
    company_id VARCHAR(50) NOT NULL REFERENCES companies(id),
    account_id VARCHAR(50) NOT NULL REFERENCES credit_accounts(id),
    payment_id VARCHAR(50) REFERENCES payments(id),
    drawdown_id VARCHAR(50),
    schedule_id VARCHAR(50) REFERENCES installment_schedules(id),
    statement_id VARCHAR(50) REFERENCES billing_statements(id),
    transaction_type VARCHAR(50) NOT NULL,
    entry_type VARCHAR(50) NOT NULL,
    amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    currency_code VARCHAR(3) NOT NULL,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS journal_entries (
    id VARCHAR(50) PRIMARY KEY,
    company_id VARCHAR(50) NOT NULL REFERENCES companies(id),
    account_id VARCHAR(50) NOT NULL REFERENCES credit_accounts(id),
    transaction_id VARCHAR(50) NOT NULL REFERENCES credit_transactions(id),
    entry_date TIMESTAMP WITH TIME ZONE NOT NULL,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS journal_lines (
    id VARCHAR(50) PRIMARY KEY,
    entry_id VARCHAR(50) NOT NULL REFERENCES journal_entries(id) ON DELETE CASCADE,
    gl_account_code VARCHAR(100) NOT NULL,
    entry_type VARCHAR(50) NOT NULL, -- 'DEBIT' or 'CREDIT'
    amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS outbox_events (
    id VARCHAR(50) PRIMARY KEY,
    company_id VARCHAR(50) NOT NULL REFERENCES companies(id),
    aggregate_type VARCHAR(50) NOT NULL,
    aggregate_id VARCHAR(50) NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    payload JSONB NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    retry_count INT NOT NULL DEFAULT 0,
    next_retry_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS funding_sources (
    id VARCHAR(50) PRIMARY KEY,
    company_id VARCHAR(50) NOT NULL REFERENCES companies(id),
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL,
    currency_code VARCHAR(3) NOT NULL,
    total_facility_limit DECIMAL(20, 4) NOT NULL DEFAULT 0,
    utilized_facility DECIMAL(20, 4) NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS credit_facilities (
    id VARCHAR(50) PRIMARY KEY,
    company_id VARCHAR(50) NOT NULL REFERENCES companies(id),
    user_id VARCHAR(50) NOT NULL,
    total_facility_limit DECIMAL(20, 4) NOT NULL DEFAULT 0,
    utilized_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    status VARCHAR(50) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS funding_allocations (
    id VARCHAR(50) PRIMARY KEY,
    company_id VARCHAR(50) NOT NULL REFERENCES companies(id),
    funding_source_id VARCHAR(50) NOT NULL REFERENCES funding_sources(id),
    account_id VARCHAR(50) NOT NULL REFERENCES credit_accounts(id),
    allocation_percentage DECIMAL(20, 6) NOT NULL DEFAULT 0,
    allocated_amount DECIMAL(20, 4) NOT NULL DEFAULT 0,
    status VARCHAR(50) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS webhook_endpoints (
    id VARCHAR(50) PRIMARY KEY,
    company_id VARCHAR(50) NOT NULL REFERENCES companies(id),
    url VARCHAR(2048) NOT NULL,
    secret VARCHAR(255) NOT NULL,
    events TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT true
);

CREATE TABLE IF NOT EXISTS webhook_delivery_logs (
    id VARCHAR(50) PRIMARY KEY,
    webhook_endpoint_id VARCHAR(50) NOT NULL REFERENCES webhook_endpoints(id),
    outbox_event_id VARCHAR(50) NOT NULL,
    http_status_code INT NOT NULL,
    request_payload TEXT NOT NULL,
    response_body TEXT,
    error_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS collection_cases (
    id VARCHAR(50) PRIMARY KEY,
    company_id VARCHAR(50) NOT NULL REFERENCES companies(id),
    account_id VARCHAR(50) NOT NULL REFERENCES credit_accounts(id),
    status VARCHAR(50) NOT NULL,
    dpd_bucket INT NOT NULL,
    assigned_amount VARCHAR(50) NOT NULL,
    assigned_agent_id VARCHAR(50),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS collection_actions (
    id VARCHAR(50) PRIMARY KEY,
    collection_case_id VARCHAR(50) NOT NULL REFERENCES collection_cases(id),
    action_type VARCHAR(50) NOT NULL,
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

