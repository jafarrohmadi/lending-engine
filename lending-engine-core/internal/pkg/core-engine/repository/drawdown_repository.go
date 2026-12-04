package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/jmoiron/sqlx"
)

// DrawdownRepository stores card authorization holds.
type DrawdownRepository interface {
	Create(ctx context.Context, drawdown *entity.Drawdown) error
	// GetByIDForUpdate locks the drawdown row. It returns aggregate.ErrDrawdownNotFound when
	// no drawdown with this id exists for the given company and account.
	GetByIDForUpdate(ctx context.Context, companyID, accountID, id string) (*entity.Drawdown, error)
	Update(ctx context.Context, drawdown *entity.Drawdown) error
}

type drawdownRepositoryImpl struct {
	ext sqlx.ExtContext
}

func NewDrawdownRepository(ext sqlx.ExtContext) DrawdownRepository {
	return &drawdownRepositoryImpl{ext: ext}
}

func (r *drawdownRepositoryImpl) Create(ctx context.Context, d *entity.Drawdown) error {
	query := `INSERT INTO credit_drawdowns (
		id, company_id, account_id, amount, settled_amount, status, transaction_id, created_at, updated_at, settled_at
	) VALUES (
		:id, :company_id, :account_id, :amount, :settled_amount, :status, :transaction_id, :created_at, :updated_at, :settled_at
	)`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, d)
	return err
}

func (r *drawdownRepositoryImpl) GetByIDForUpdate(ctx context.Context, companyID, accountID, id string) (*entity.Drawdown, error) {
	query := `SELECT * FROM credit_drawdowns WHERE id = $1 AND company_id = $2 AND account_id = $3 FOR UPDATE`
	var d entity.Drawdown
	if err := sqlx.GetContext(ctx, r.ext, &d, query, id, companyID, accountID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, aggregate.ErrDrawdownNotFound
		}
		return nil, err
	}
	return &d, nil
}

func (r *drawdownRepositoryImpl) Update(ctx context.Context, d *entity.Drawdown) error {
	query := `UPDATE credit_drawdowns SET
		settled_amount = :settled_amount,
		status = :status,
		transaction_id = :transaction_id,
		updated_at = :updated_at,
		settled_at = :settled_at
	WHERE id = :id AND company_id = :company_id`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, d)
	return err
}
