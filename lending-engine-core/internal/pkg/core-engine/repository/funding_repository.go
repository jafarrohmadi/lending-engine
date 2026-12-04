package repository

import (
	"context"
	"github.com/crediq/core/pkg/tenant"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/jmoiron/sqlx"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
)

// FundingSourceRepository manages FundingSource Aggregate Roots.
// A FundingSource has its own lifecycle, identity, and company-level scope —
// it is independent of any single CreditAccount.
type FundingSourceRepository interface {
	CreateSource(ctx context.Context, source *aggregate.FundingSource) error
	GetSourceByID(ctx context.Context, id string) (*aggregate.FundingSource, error)
	ListSourcesByCompanyAndCurrency(ctx context.Context, companyID string, currencyCode string) ([]aggregate.FundingSource, error)
	UpdateSource(ctx context.Context, source *aggregate.FundingSource) error
}

// FundingAllocationRepository manages FundingAllocation entities.
// Allocations are always accessed in the context of a CreditAccount.
type FundingAllocationRepository interface {
	CreateAllocation(ctx context.Context, allocation *entity.FundingAllocation) error
	ListAllocationsByAccountID(ctx context.Context, accountID string) ([]entity.FundingAllocation, error)
	UpdateAllocation(ctx context.Context, allocation *entity.FundingAllocation) error
}

// FundingRepository is a convenience alias that composes both sub-interfaces.
// It is kept for backward compatibility with existing UnitOfWork consumers.
// Prefer the focused interfaces (FundingSourceRepository /
// FundingAllocationRepository) in new code.
//
// Deprecated: use FundingSourceRepository and FundingAllocationRepository.
type FundingRepository interface {
	FundingSourceRepository
	FundingAllocationRepository
}

type fundingRepositoryImpl struct {
	ext sqlx.ExtContext
}

func NewFundingRepository(ext sqlx.ExtContext) FundingRepository {
	return &fundingRepositoryImpl{ext: ext}
}

func (r *fundingRepositoryImpl) CreateSource(ctx context.Context, source *aggregate.FundingSource) error {
	query := `INSERT INTO funding_sources (
		id, company_id, name, type, currency_code, total_facility_limit, utilized_facility, created_at, updated_at
	) VALUES (
		:id, :company_id, :name, :type, :currency_code, :total_facility_limit, :utilized_facility, :created_at, :updated_at
	)`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, source)
	return err
}

func (r *fundingRepositoryImpl) GetSourceByID(ctx context.Context, id string) (*aggregate.FundingSource, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM funding_sources WHERE id = $1 AND ($2::text = '' OR company_id = $2) FOR UPDATE`
	var source aggregate.FundingSource
	if err := sqlx.GetContext(ctx, r.ext, &source, query, id, scope); err != nil {
		return nil, err
	}
	return &source, nil
}

func (r *fundingRepositoryImpl) ListSourcesByCompanyAndCurrency(ctx context.Context, companyID string, currencyCode string) ([]aggregate.FundingSource, error) {
	query := `SELECT * FROM funding_sources WHERE company_id = $1 AND currency_code = $2 ORDER BY created_at ASC FOR UPDATE`
	var sources []aggregate.FundingSource
	if err := sqlx.SelectContext(ctx, r.ext, &sources, query, companyID, currencyCode); err != nil {
		return nil, err
	}
	return sources, nil
}

func (r *fundingRepositoryImpl) UpdateSource(ctx context.Context, source *aggregate.FundingSource) error {
	query := `UPDATE funding_sources SET 
		utilized_facility = :utilized_facility, 
		updated_at = :updated_at 
		WHERE id = :id`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, source)
	return err
}

func (r *fundingRepositoryImpl) CreateAllocation(ctx context.Context, allocation *entity.FundingAllocation) error {
	query := `INSERT INTO funding_allocations (
		id, company_id, funding_source_id, account_id, allocation_percentage, allocated_amount, status, created_at, updated_at
	) VALUES (
		:id, :company_id, :funding_source_id, :account_id, :allocation_percentage, :allocated_amount, :status, :created_at, :updated_at
	)`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, allocation)
	return err
}

func (r *fundingRepositoryImpl) ListAllocationsByAccountID(ctx context.Context, accountID string) ([]entity.FundingAllocation, error) {
	scope, err := tenant.Scope(ctx)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM funding_allocations WHERE account_id = $1 AND status = 'ACTIVE' AND ($2::text = '' OR company_id = $2) ORDER BY created_at ASC`
	var allocations []entity.FundingAllocation
	if err := sqlx.SelectContext(ctx, r.ext, &allocations, query, accountID, scope); err != nil {
		return nil, err
	}
	return allocations, nil
}

func (r *fundingRepositoryImpl) UpdateAllocation(ctx context.Context, allocation *entity.FundingAllocation) error {
	query := `UPDATE funding_allocations SET 
		allocation_percentage = :allocation_percentage,
		allocated_amount = :allocated_amount, 
		status = :status, 
		updated_at = :updated_at 
		WHERE id = :id`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, allocation)
	return err
}
