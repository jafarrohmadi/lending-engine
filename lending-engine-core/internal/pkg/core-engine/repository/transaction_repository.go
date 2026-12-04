package repository

import (
	"context"
	"github.com/crediq/core/pkg/contextdecorator"
	"github.com/crediq/core/pkg/tenant"

	"github.com/jmoiron/sqlx"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
)

type TransactionRepository interface {
	Create(ctx context.Context, txn *entity.CreditTransaction) error
	ListByAccountID(ctx context.Context, accountID string) ([]entity.CreditTransaction, error)
	ListByPaymentID(ctx context.Context, paymentID string) ([]entity.CreditTransaction, error)
}

type transactionRepositoryImpl struct {
	ext sqlx.ExtContext
	// DB connection
}

func NewTransactionRepository(ext sqlx.ExtContext) TransactionRepository {
	return &transactionRepositoryImpl{ext: ext}
}

func (r *transactionRepositoryImpl) Create(ctx context.Context, txn *entity.CreditTransaction) error {
	if txn.CreatedBy == nil {
		if user := contextdecorator.NewContextDecorator().GetUserIDCtx(ctx); user != "" {
			txn.CreatedBy = &user
		}
	}
	query := `INSERT INTO credit_transactions (
		id, company_id, account_id, payment_id, drawdown_id, schedule_id, statement_id,
		transaction_type, entry_type, amount, currency_code, description, created_by, created_at, updated_at
	) VALUES (
		:id, :company_id, :account_id, :payment_id, :drawdown_id, :schedule_id, :statement_id,
		:transaction_type, :entry_type, :amount, :currency_code, :description, :created_by, :created_at, :updated_at
	)`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, txn)
	return err
}

func (r *transactionRepositoryImpl) ListByAccountID(ctx context.Context, accountID string) ([]entity.CreditTransaction, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM credit_transactions WHERE account_id = $1 AND ($2::text = '' OR company_id = $2) ORDER BY created_at ASC`
	var txns []entity.CreditTransaction
	if err := sqlx.SelectContext(ctx, r.ext, &txns, query, accountID, scope); err != nil {
		return nil, err
	}
	return txns, nil
}

func (r *transactionRepositoryImpl) ListByPaymentID(ctx context.Context, paymentID string) ([]entity.CreditTransaction, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM credit_transactions WHERE payment_id = $1 AND ($2::text = '' OR company_id = $2) ORDER BY created_at ASC`
	var txns []entity.CreditTransaction
	if err := sqlx.SelectContext(ctx, r.ext, &txns, query, paymentID, scope); err != nil {
		return nil, err
	}
	return txns, nil
}
