package repository

import (
	"context"

	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/jmoiron/sqlx"
)

type CompanyRepository interface {
	Create(ctx context.Context, company *aggregate.Company) error
	GetByID(ctx context.Context, id string) (*aggregate.Company, error)
}

type companyRepositoryImpl struct {
	ext sqlx.ExtContext
}

func NewCompanyRepository(ext sqlx.ExtContext) CompanyRepository {
	return &companyRepositoryImpl{ext: ext}
}

func (r *companyRepositoryImpl) Create(ctx context.Context, company *aggregate.Company) error {
	query := `INSERT INTO companies (id, name, status, created_at) 
	          VALUES (:id, :name, :status, :created_at)`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, company)
	return err
}

func (r *companyRepositoryImpl) GetByID(ctx context.Context, id string) (*aggregate.Company, error) {
	query := `SELECT id, name, status, created_at FROM companies WHERE id = $1`
	var company aggregate.Company
	if err := sqlx.GetContext(ctx, r.ext, &company, query, id); err != nil {
		return nil, err
	}
	return &company, nil
}
