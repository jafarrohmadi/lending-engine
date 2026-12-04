package repository

import (
	"context"
	"github.com/crediq/core/pkg/tenant"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/jmoiron/sqlx"
)

type PaymentRepository interface {
	Create(ctx context.Context, payment *aggregate.Payment) error
	GetByID(ctx context.Context, id string) (*aggregate.Payment, error)
	GetByIDForUpdate(ctx context.Context, id string) (*aggregate.Payment, error)
	ListByAccountID(ctx context.Context, accountID string) ([]aggregate.Payment, error)
	Update(ctx context.Context, payment *aggregate.Payment) error
}

type paymentRepositoryImpl struct {
	ext sqlx.ExtContext
	// DB connection
}

func NewPaymentRepository(ext sqlx.ExtContext) PaymentRepository {
	return &paymentRepositoryImpl{ext: ext}
}

func (r *paymentRepositoryImpl) Create(ctx context.Context, payment *aggregate.Payment) error {
	query := `INSERT INTO payments (
		id, company_id, account_id, status, amount, currency_code, idempotency_key,
		payment_method, payment_channel, external_reference, metadata, created_at, updated_at
	) VALUES (
		:id, :company_id, :account_id, :status, :amount, :currency_code, :idempotency_key,
		:payment_method, :payment_channel, :external_reference, :metadata, :created_at, :updated_at
	)`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, payment)
	return err
}

func (r *paymentRepositoryImpl) Update(ctx context.Context, payment *aggregate.Payment) error {
	query := `UPDATE payments SET
		status = :status,
		updated_at = :updated_at
	WHERE id = :id`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, payment)
	return err
}

func (r *paymentRepositoryImpl) ListByAccountID(ctx context.Context, accountID string) ([]aggregate.Payment, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM payments WHERE account_id = $1 AND ($2::text = '' OR company_id = $2) ORDER BY created_at ASC`
	var payments []aggregate.Payment
	if err := sqlx.SelectContext(ctx, r.ext, &payments, query, accountID, scope); err != nil {
		return nil, err
	}
	return payments, nil
}

func (r *paymentRepositoryImpl) GetByID(ctx context.Context, id string) (*aggregate.Payment, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM payments WHERE id = $1 AND ($2::text = '' OR company_id = $2)`
	var payment aggregate.Payment
	if err := sqlx.GetContext(ctx, r.ext, &payment, query, id, scope); err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *paymentRepositoryImpl) GetByIDForUpdate(ctx context.Context, id string) (*aggregate.Payment, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM payments WHERE id = $1 AND ($2::text = '' OR company_id = $2) FOR UPDATE`
	var payment aggregate.Payment
	if err := sqlx.GetContext(ctx, r.ext, &payment, query, id, scope); err != nil {
		return nil, err
	}
	return &payment, nil
}
