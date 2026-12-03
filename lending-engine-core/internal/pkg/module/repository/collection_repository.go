package repository

import (
	"context"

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
	) VALUES (
		:id, :company_id, :account_id, :status, :dpd_bucket, :assigned_amount, :assigned_agent_id, :created_at
	)`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, cCase)
	return err
}

func (r *collectionRepositoryImpl) GetCaseByID(ctx context.Context, id string) (*aggregate.CollectionCase, error) {
	query := `SELECT * FROM collection_cases WHERE id = $1`
	var cCase aggregate.CollectionCase
	if err := sqlx.GetContext(ctx, r.ext, &cCase, query, id); err != nil {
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
	query := `SELECT * FROM collection_actions WHERE collection_case_id = $1 ORDER BY created_at DESC`
	var actions []entity.CollectionAction
	if err := sqlx.SelectContext(ctx, r.ext, &actions, query, caseID); err != nil {
		return nil, err
	}
	return actions, nil
}
