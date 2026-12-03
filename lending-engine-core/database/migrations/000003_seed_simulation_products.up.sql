INSERT INTO companies (id, name, status, created_at, updated_at)
VALUES (
    'crediq-public-simulation',
    'Crediq Public Simulation Company',
    'ACTIVE',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
) ON CONFLICT (id) DO NOTHING;

INSERT INTO credit_products (
    id, company_id, name, repayment_structure, currency_code,
    min_loan_amount, max_loan_amount, min_tenor, max_tenor, max_restructure_count,
    interest_rate, interest_type, days_in_year, repayment_number_of_installments, repayment_period_unit,
    penalty_rate, repayment_allocation_order, processing_fee_value, processing_fee_type, processing_fee_frequency,
    minimum_payment_percentage, overpayment_handling, default_dpd_threshold, is_simulation, enable_journal_entries,
    account_direction, penalty_booking_type, reamortization_strategy, restructure_fee_handling,
    created_at, updated_at
) VALUES 
(
    'kpr-db-standar', 'crediq-public-simulation', 'KPR - Declining Balance Standar', 'INSTALLMENT_BASED', 'IDR',
    0.0000, 9999999999.0000, 1, 360, 3,
    0.0900, 'DECLINING_BALANCE', '360', 120, 'MONTHS',
    0.1000, 'PENALTY,FEE,INTEREST,PRINCIPAL', 0.0000, 'FLAT', 'ONE_TIME',
    0.0000, 'ADVANCE_PAYMENT', 90, true, false,
    'LENDING', 'REVENUE', 'PROPORTIONAL', 'SEPARATE_BILLING',
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
),
(
    'kpr-flat-rate', 'crediq-public-simulation', 'KPR - Flat Rate', 'INSTALLMENT_BASED', 'IDR',
    0.0000, 9999999999.0000, 1, 360, 3,
    0.0700, 'FLAT', '360', 120, 'MONTHS',
    0.1000, 'PENALTY,FEE,INTEREST,PRINCIPAL', 0.0000, 'FLAT', 'ONE_TIME',
    0.0000, 'ADVANCE_PAYMENT', 90, true, false,
    'LENDING', 'REVENUE', 'PROPORTIONAL', 'SEPARATE_BILLING',
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
),
(
    'kpr-fixed-2yr', 'crediq-public-simulation', 'KPR - Fixed 2 Years', 'INSTALLMENT_BASED', 'IDR',
    0.0000, 9999999999.0000, 1, 360, 3,
    0.0500, 'DECLINING_BALANCE', '360', 120, 'MONTHS',
    0.1000, 'PENALTY,FEE,INTEREST,PRINCIPAL', 0.0000, 'FLAT', 'ONE_TIME',
    0.0000, 'ADVANCE_PAYMENT', 90, true, false,
    'LENDING', 'REVENUE', 'PROPORTIONAL', 'SEPARATE_BILLING',
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
),
(
    'kpr-floating', 'crediq-public-simulation', 'KPR - Floating Estimasi', 'INSTALLMENT_BASED', 'IDR',
    0.0000, 9999999999.0000, 1, 360, 3,
    0.1000, 'DECLINING_BALANCE', '360', 120, 'MONTHS',
    0.1000, 'PENALTY,FEE,INTEREST,PRINCIPAL', 0.0000, 'FLAT', 'ONE_TIME',
    0.0000, 'ADVANCE_PAYMENT', 90, true, false,
    'LENDING', 'REVENUE', 'PROPORTIONAL', 'SEPARATE_BILLING',
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
);
