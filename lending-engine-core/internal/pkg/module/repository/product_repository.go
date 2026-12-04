package repository

import (
	"github.com/crediq/core/pkg/tenant"
	"context"

	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/jmoiron/sqlx"
)

type ProductRepository interface {
	Create(ctx context.Context, product *aggregate.CreditProduct) error
	GetByID(ctx context.Context, id string) (*aggregate.CreditProduct, error)
	ListByCompanyID(ctx context.Context, companyID string) ([]aggregate.CreditProduct, error)
}

type productRepositoryImpl struct {
	ext sqlx.ExtContext
}

func NewProductRepository(ext sqlx.ExtContext) ProductRepository {
	return &productRepositoryImpl{ext: ext}
}

func (r *productRepositoryImpl) Create(ctx context.Context, product *aggregate.CreditProduct) error {
	query := `INSERT INTO credit_products (
		id, company_id, name, repayment_structure, currency_code, min_loan_amount, max_loan_amount,
		min_tenor, max_tenor, max_restructure_count, interest_rate, interest_type, days_in_year,
		repayment_number_of_installments, repayment_period_unit, penalty_rate, repayment_allocation_order,
		processing_fee_value, processing_fee_type, processing_fee_frequency, minimum_payment_percentage,
		overpayment_handling, reamortization_strategy, restructure_fee_handling, account_direction,
		penalty_booking_type, enable_interest_penalty_cap, interest_penalty_cap_percentage,
		arrears_tolerance_period, default_dpd_threshold, statement_due_days, enable_journal_entries, is_simulation, gl_cash_account_code,
		gl_principal_portfolio_code, gl_interest_receivable_code, gl_interest_income_code,
		gl_penalty_income_code, gl_fee_income_code, gl_bad_debt_expense_code, gl_advance_payment_code, created_at, updated_at
	) VALUES (
		:id, :company_id, :name, :repayment_structure, :currency_code, :min_loan_amount, :max_loan_amount,
		:min_tenor, :max_tenor, :max_restructure_count, :interest_rate, :interest_type, :days_in_year,
		:repayment_number_of_installments, :repayment_period_unit, :penalty_rate, :repayment_allocation_order,
		:processing_fee_value, :processing_fee_type, :processing_fee_frequency, :minimum_payment_percentage,
		:overpayment_handling, :reamortization_strategy, :restructure_fee_handling, :account_direction,
		:penalty_booking_type, :enable_interest_penalty_cap, :interest_penalty_cap_percentage,
		:arrears_tolerance_period, :default_dpd_threshold, :statement_due_days, :enable_journal_entries, :is_simulation, :gl_cash_account_code,
		:gl_principal_portfolio_code, :gl_interest_receivable_code, :gl_interest_income_code,
		:gl_penalty_income_code, :gl_fee_income_code, :gl_bad_debt_expense_code, :gl_advance_payment_code, :created_at, :updated_at
	)`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, product)
	return err
}

func (r *productRepositoryImpl) GetByID(ctx context.Context, id string) (*aggregate.CreditProduct, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT 
		id, company_id, name, repayment_structure, currency_code, min_loan_amount, max_loan_amount,
		min_tenor, max_tenor, max_restructure_count, interest_rate, interest_type, days_in_year,
		repayment_number_of_installments, repayment_period_unit, penalty_rate, repayment_allocation_order,
		processing_fee_value, processing_fee_type, processing_fee_frequency, minimum_payment_percentage,
		overpayment_handling, 
		COALESCE(reamortization_strategy, '') AS reamortization_strategy, 
		COALESCE(restructure_fee_handling, '') AS restructure_fee_handling, 
		COALESCE(account_direction, '') AS account_direction, 
		COALESCE(penalty_booking_type, '') AS penalty_booking_type, 
		enable_interest_penalty_cap, 
		COALESCE(interest_penalty_cap_percentage::text, '0.0000') AS interest_penalty_cap_percentage, 
		arrears_tolerance_period, default_dpd_threshold, statement_due_days, enable_journal_entries, is_simulation, 
		COALESCE(gl_cash_account_code, '') AS gl_cash_account_code, 
		COALESCE(gl_principal_portfolio_code, '') AS gl_principal_portfolio_code, 
		COALESCE(gl_interest_receivable_code, '') AS gl_interest_receivable_code, 
		COALESCE(gl_interest_income_code, '') AS gl_interest_income_code, 
		COALESCE(gl_penalty_income_code, '') AS gl_penalty_income_code, 
		COALESCE(gl_fee_income_code, '') AS gl_fee_income_code, 
		COALESCE(gl_bad_debt_expense_code, '') AS gl_bad_debt_expense_code, 
		gl_advance_payment_code,
		created_at, updated_at
	FROM credit_products WHERE id = $1 AND ($2::text = '' OR company_id = $2)`
	var product aggregate.CreditProduct
	if err := sqlx.GetContext(ctx, r.ext, &product, query, id, scope); err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepositoryImpl) ListByCompanyID(ctx context.Context, companyID string) ([]aggregate.CreditProduct, error) {
	query := `SELECT 
		id, company_id, name, repayment_structure, currency_code, min_loan_amount, max_loan_amount,
		min_tenor, max_tenor, max_restructure_count, interest_rate, interest_type, days_in_year,
		repayment_number_of_installments, repayment_period_unit, penalty_rate, repayment_allocation_order,
		processing_fee_value, processing_fee_type, processing_fee_frequency, minimum_payment_percentage,
		overpayment_handling, 
		COALESCE(reamortization_strategy, '') AS reamortization_strategy, 
		COALESCE(restructure_fee_handling, '') AS restructure_fee_handling, 
		COALESCE(account_direction, '') AS account_direction, 
		COALESCE(penalty_booking_type, '') AS penalty_booking_type, 
		enable_interest_penalty_cap, 
		COALESCE(interest_penalty_cap_percentage::text, '0.0000') AS interest_penalty_cap_percentage, 
		arrears_tolerance_period, default_dpd_threshold, statement_due_days, enable_journal_entries, is_simulation, 
		COALESCE(gl_cash_account_code, '') AS gl_cash_account_code, 
		COALESCE(gl_principal_portfolio_code, '') AS gl_principal_portfolio_code, 
		COALESCE(gl_interest_receivable_code, '') AS gl_interest_receivable_code, 
		COALESCE(gl_interest_income_code, '') AS gl_interest_income_code, 
		COALESCE(gl_penalty_income_code, '') AS gl_penalty_income_code, 
		COALESCE(gl_fee_income_code, '') AS gl_fee_income_code, 
		COALESCE(gl_bad_debt_expense_code, '') AS gl_bad_debt_expense_code, 
		gl_advance_payment_code,
		created_at, updated_at
	FROM credit_products WHERE company_id = $1`
	var products []aggregate.CreditProduct
	if err := sqlx.SelectContext(ctx, r.ext, &products, query, companyID); err != nil {
		return nil, err
	}
	return products, nil
}
