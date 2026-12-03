package usecase

import (
	"context"
	"fmt"

	"github.com/crediq/core/internal/pkg/module/application/command"
	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/crediq/core/internal/pkg/module/repository"
)

type CreateCompanyUsecase interface {
	Execute(ctx context.Context, cmd command.CreateCompanyCommand) (*aggregate.Company, error)
}

type createCompanyUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewCreateCompanyUsecase(tm repository.TransactionManager) CreateCompanyUsecase {
	return &createCompanyUsecaseImpl{
		txManager: tm,
	}
}

func (u *createCompanyUsecaseImpl) Execute(ctx context.Context, cmd command.CreateCompanyCommand) (*aggregate.Company, error) {
	company := aggregate.BuildCompany(cmd.Name)
	err := u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		return uow.CompanyRepo().Create(ctx, company)
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create company: %w", err)
	}

	return company, nil
}
