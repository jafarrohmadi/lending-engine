package repository

import (
	"context"
	"github.com/crediq/core/pkg/tenant"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/jmoiron/sqlx"
)

type AccountRepository interface {
	Create(ctx context.Context, account *aggregate.CreditAccount) error
	GetByID(ctx context.Context, id string) (*aggregate.CreditAccount, error)
	GetByIDForUpdate(ctx context.Context, id string) (*aggregate.CreditAccount, error)
	Update(ctx context.Context, account *aggregate.CreditAccount) error
	ListActiveAccounts(ctx context.Context) ([]aggregate.CreditAccount, error)
}

type accountRepositoryImpl struct {
	ext sqlx.ExtContext
}

func NewAccountRepository(ext sqlx.ExtContext) AccountRepository {
	return &accountRepositoryImpl{ext: ext}
}

func (r *accountRepositoryImpl) Create(ctx context.Context, account *aggregate.CreditAccount) error {
	query := `INSERT INTO credit_accounts (
		id, company_id, product_version_id, user_id, state, currency_code, credit_limit, original_principal,
		eod_balance_principal, reserved_amount, advance_payment_balance, days_past_due, days_past_due_max,
		days_in_arrears, days_in_arrears_max, restructure_count, next_due_date, last_update_eod_balance_principal,
		eod_balance_principal_last_processed_transaction, last_set_to_arrears_date, last_interest_applied_date,
		last_penalty_applied_date, last_account_appraisal_date, due_principal, due_interest, due_penalty, due_fee,
		paid_principal, paid_interest, paid_penalty, paid_fee, metadata, repayment_structure, repayment_number_of_installments,
		repayment_period_unit, interest_rate, interest_type, days_in_year, penalty_rate, repayment_allocation_order,
		overpayment_handling, billing_cycle_date, max_restructure_count, reamortization_strategy, restructure_fee_handling, enable_interest_penalty_cap,
		interest_penalty_cap_percentage, minimum_payment_percentage, arrears_tolerance_period, default_dpd_threshold, statement_due_days, enable_journal_entries,
		account_direction, penalty_booking_type,
		gl_cash_account_code, gl_principal_portfolio_code, gl_interest_receivable_code,
		gl_interest_income_code, gl_penalty_income_code, gl_fee_income_code, gl_bad_debt_expense_code, gl_advance_payment_code,
		created_at, updated_at
	) VALUES (
		:id, :company_id, :product_version_id, :user_id, :state, :currency_code, :credit_limit, :original_principal,
		:eod_balance_principal, :reserved_amount, :advance_payment_balance, :days_past_due, :days_past_due_max,
		:days_in_arrears, :days_in_arrears_max, :restructure_count, :next_due_date, :last_update_eod_balance_principal,
		:eod_balance_principal_last_processed_transaction, :last_set_to_arrears_date, :last_interest_applied_date,
		:last_penalty_applied_date, :last_account_appraisal_date, :due_principal, :due_interest, :due_penalty, :due_fee,
		:paid_principal, :paid_interest, :paid_penalty, :paid_fee, :metadata, :repayment_structure, :repayment_number_of_installments,
		:repayment_period_unit, :interest_rate, :interest_type, :days_in_year, :penalty_rate, :repayment_allocation_order,
		:overpayment_handling, :billing_cycle_date, :max_restructure_count, :reamortization_strategy, :restructure_fee_handling, :enable_interest_penalty_cap,
		:interest_penalty_cap_percentage, :minimum_payment_percentage, :arrears_tolerance_period, :default_dpd_threshold, :statement_due_days, :enable_journal_entries,
		:account_direction, :penalty_booking_type,
		:gl_cash_account_code, :gl_principal_portfolio_code, :gl_interest_receivable_code,
		:gl_interest_income_code, :gl_penalty_income_code, :gl_fee_income_code, :gl_bad_debt_expense_code, :gl_advance_payment_code,
		:created_at, :updated_at
	)`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, account)
	return err
}

func (r *accountRepositoryImpl) GetByID(ctx context.Context, id string) (*aggregate.CreditAccount, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM credit_accounts WHERE id = $1 AND ($2::text = '' OR company_id = $2)`
	var account aggregate.CreditAccount
	if err := sqlx.GetContext(ctx, r.ext, &account, query, id, scope); err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *accountRepositoryImpl) GetByIDForUpdate(ctx context.Context, id string) (*aggregate.CreditAccount, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM credit_accounts WHERE id = $1 AND ($2::text = '' OR company_id = $2) FOR UPDATE`
	var account aggregate.CreditAccount
	if err := sqlx.GetContext(ctx, r.ext, &account, query, id, scope); err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *accountRepositoryImpl) Update(ctx context.Context, account *aggregate.CreditAccount) error {
	query := `UPDATE credit_accounts SET
		state = :state,
		original_principal = :original_principal,
		interest_rate = :interest_rate,
		repayment_number_of_installments = :repayment_number_of_installments,
		reamortization_strategy = :reamortization_strategy,
		restructure_fee_handling = :restructure_fee_handling,
		eod_balance_principal = :eod_balance_principal,
		reserved_amount = :reserved_amount,
		advance_payment_balance = :advance_payment_balance,
		days_past_due = :days_past_due,
		days_past_due_max = :days_past_due_max,
		days_in_arrears = :days_in_arrears,
		days_in_arrears_max = :days_in_arrears_max,
		restructure_count = :restructure_count,
		next_due_date = :next_due_date,
		last_update_eod_balance_principal = :last_update_eod_balance_principal,
		eod_balance_principal_last_processed_transaction = :eod_balance_principal_last_processed_transaction,
		last_set_to_arrears_date = :last_set_to_arrears_date,
		last_interest_applied_date = :last_interest_applied_date,
		last_penalty_applied_date = :last_penalty_applied_date,
		last_account_appraisal_date = :last_account_appraisal_date,
		due_principal = :due_principal,
		due_interest = :due_interest,
		due_penalty = :due_penalty,
		due_fee = :due_fee,
		paid_principal = :paid_principal,
		paid_interest = :paid_interest,
		paid_penalty = :paid_penalty,
		paid_fee = :paid_fee,
		metadata = :metadata,
		gl_cash_account_code = :gl_cash_account_code,
		gl_principal_portfolio_code = :gl_principal_portfolio_code,
		gl_interest_receivable_code = :gl_interest_receivable_code,
		gl_interest_income_code = :gl_interest_income_code,
		gl_penalty_income_code = :gl_penalty_income_code,
		gl_fee_income_code = :gl_fee_income_code,
		gl_bad_debt_expense_code = :gl_bad_debt_expense_code,
		updated_at = :updated_at
	WHERE id = :id`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, account)
	return err
}

func (r *accountRepositoryImpl) ListActiveAccounts(ctx context.Context) ([]aggregate.CreditAccount, error) {
	// Include DEFAULT and FROZEN so EOD keeps updating DaysPastDue.
	// WRITE_OFF, CLOSED, and PENDING are excluded: they need no daily batch processing.
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM credit_accounts WHERE state IN ('ACTIVE', 'IN_ARREARS', 'DEFAULT', 'FROZEN') AND ($1::text = '' OR company_id = $1)`
	var accounts []aggregate.CreditAccount
	if err := sqlx.SelectContext(ctx, r.ext, &accounts, query, scope); err != nil {
		return nil, err
	}
	return accounts, nil
}
