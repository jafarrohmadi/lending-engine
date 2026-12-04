package repository

import (
	"context"
	"github.com/crediq/core/pkg/tenant"

	"github.com/jmoiron/sqlx"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
)

type BillingStatementRepository interface {
	Create(ctx context.Context, statement *entity.BillingStatement) error
	Update(ctx context.Context, statement *entity.BillingStatement) error
	ListByAccountID(ctx context.Context, accountID string) ([]entity.BillingStatement, error)
	GetCurrentUnbilled(ctx context.Context, accountID string) (*entity.BillingStatement, error)
}

type billingStatementRepositoryImpl struct {
	ext sqlx.ExtContext
	// DB connection
}

func NewBillingStatementRepository(ext sqlx.ExtContext) BillingStatementRepository {
	return &billingStatementRepositoryImpl{ext: ext}
}

func (r *billingStatementRepositoryImpl) Create(ctx context.Context, stmt *entity.BillingStatement) error {
	query := `INSERT INTO billing_statements (
		id, company_id, account_id, statement_date, due_date, state,
		previous_balance, total_transactions, total_payments, total_fees,
		total_interest, total_penalties, closing_balance, minimum_payment_due,
		due_principal_amount, due_interest_amount, due_fee_amount, due_penalty_amount,
		paid_principal_amount, paid_interest_amount, paid_fee_amount, paid_penalty_amount,
		days_past_due, last_penalty_applied_date, created_at, updated_at
	) VALUES (
		:id, :company_id, :account_id, :statement_date, :due_date, :state,
		:previous_balance, :total_transactions, :total_payments, :total_fees,
		:total_interest, :total_penalties, :closing_balance, :minimum_payment_due,
		:due_principal_amount, :due_interest_amount, :due_fee_amount, :due_penalty_amount,
		:paid_principal_amount, :paid_interest_amount, :paid_fee_amount, :paid_penalty_amount,
		:days_past_due, :last_penalty_applied_date, :created_at, :updated_at
	)`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, stmt)
	return err
}

func (r *billingStatementRepositoryImpl) Update(ctx context.Context, stmt *entity.BillingStatement) error {
	query := `UPDATE billing_statements SET
		state = :state,
		previous_balance = :previous_balance,
		total_transactions = :total_transactions,
		total_payments = :total_payments,
		total_fees = :total_fees,
		total_interest = :total_interest,
		total_penalties = :total_penalties,
		closing_balance = :closing_balance,
		minimum_payment_due = :minimum_payment_due,
		due_principal_amount = :due_principal_amount,
		due_interest_amount = :due_interest_amount,
		due_fee_amount = :due_fee_amount,
		due_penalty_amount = :due_penalty_amount,
		paid_principal_amount = :paid_principal_amount,
		paid_interest_amount = :paid_interest_amount,
		paid_fee_amount = :paid_fee_amount,
		paid_penalty_amount = :paid_penalty_amount,
		days_past_due = :days_past_due,
		last_penalty_applied_date = :last_penalty_applied_date,
		updated_at = :updated_at
	WHERE id = :id`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, stmt)
	return err
}

func (r *billingStatementRepositoryImpl) ListByAccountID(ctx context.Context, accountID string) ([]entity.BillingStatement, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM billing_statements WHERE account_id = $1 AND ($2::text = '' OR company_id = $2) ORDER BY statement_date ASC`
	var statements []entity.BillingStatement
	if err := sqlx.SelectContext(ctx, r.ext, &statements, query, accountID, scope); err != nil {
		return nil, err
	}
	return statements, nil
}

func (r *billingStatementRepositoryImpl) GetCurrentUnbilled(ctx context.Context, accountID string) (*entity.BillingStatement, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM billing_statements WHERE account_id = $1 AND state = 'UNBILLED' AND ($2::text = '' OR company_id = $2) ORDER BY statement_date DESC LIMIT 1`
	var statement entity.BillingStatement
	if err := sqlx.GetContext(ctx, r.ext, &statement, query, accountID, scope); err != nil {
		return nil, err
	}
	return &statement, nil
}

func (r *billingStatementRepositoryImpl) GetByID(ctx context.Context, id string) (*entity.BillingStatement, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM billing_statements WHERE id = $1 AND ($2::text = '' OR company_id = $2)`
	var statement entity.BillingStatement
	if err := sqlx.GetContext(ctx, r.ext, &statement, query, id, scope); err != nil {
		return nil, err
	}
	return &statement, nil
}
