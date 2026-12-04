package repository

import (
	"context"
	"database/sql"
	"github.com/crediq/core/pkg/tenant"

	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/crediq/core/internal/pkg/module/domain/entity"
	"github.com/jmoiron/sqlx"
)

type CollectionRepository interface {
	CreateCase(ctx context.Context, cCase *aggregate.CollectionCase) error
	GetCaseByID(ctx context.Context, id string) (*aggregate.CollectionCase, error)
	ListCases(ctx context.Context, companyID string) ([]aggregate.CollectionCase, error)
	CreateAction(ctx context.Context, action *entity.CollectionAction) error
	ListActionsByCaseID(ctx context.Context, caseID string) ([]entity.CollectionAction, error)
}

type collectionRepositoryImpl struct {
	ext sqlx.ExtContext
}

func NewCollectionRepository(ext sqlx.ExtContext) CollectionRepository {
	return &collectionRepositoryImpl{ext: ext}
}

func (r *collectionRepositoryImpl) CreateCase(ctx context.Context, cCase *aggregate.CollectionCase) error {
	query := `INSERT INTO collection_cases (
		id, company_id, account_id, status, dpd_bucket, assigned_amount, assigned_agent_id, created_at
	)
	SELECT :id, :company_id, :account_id, :status, :dpd_bucket, :assigned_amount, :assigned_agent_id, :created_at
	WHERE EXISTS (
		SELECT 1 FROM credit_accounts WHERE id = :account_id AND company_id = :company_id
	)`
	res, err := sqlx.NamedExecContext(ctx, r.ext, query, cCase)
	if err != nil {
		return err
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *collectionRepositoryImpl) GetCaseByID(ctx context.Context, id string) (*aggregate.CollectionCase, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM collection_cases WHERE id = $1 AND ($2::text = '' OR company_id = $2)`
	var cCase aggregate.CollectionCase
	if err := sqlx.GetContext(ctx, r.ext, &cCase, query, id, scope); err != nil {
		return nil, err
	}
	return &cCase, nil
}

func (r *collectionRepositoryImpl) ListCases(ctx context.Context, companyID string) ([]aggregate.CollectionCase, error) {
	query := `SELECT * FROM collection_cases WHERE company_id = $1 ORDER BY created_at DESC`
	var cases []aggregate.CollectionCase
	if err := sqlx.SelectContext(ctx, r.ext, &cases, query, companyID); err != nil {
		return nil, err
	}
	return cases, nil
}

func (r *collectionRepositoryImpl) CreateAction(ctx context.Context, action *entity.CollectionAction) error {
	query := `INSERT INTO collection_actions (
		id, collection_case_id, action_type, notes, created_at
	) VALUES (
		:id, :collection_case_id, :action_type, :notes, :created_at
	)`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, action)
	return err
}

func (r *collectionRepositoryImpl) ListActionsByCaseID(ctx context.Context, caseID string) ([]entity.CollectionAction, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT a.* FROM collection_actions a
		JOIN collection_cases c ON c.id = a.collection_case_id
		WHERE a.collection_case_id = $1 AND ($2::text = '' OR c.company_id = $2)
		ORDER BY a.created_at DESC`
	var actions []entity.CollectionAction
	if err := sqlx.SelectContext(ctx, r.ext, &actions, query, caseID, scope); err != nil {
		return nil, err
	}
	return actions, nil
}
