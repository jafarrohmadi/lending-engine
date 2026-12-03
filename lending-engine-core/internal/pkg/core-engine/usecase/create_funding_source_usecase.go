package usecase

import (
	"context"
	"fmt"

	"github.com/crediq/core/internal/pkg/core-engine/application/command"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

type CreateFundingSourceUsecase interface {
	Execute(ctx context.Context, cmd command.CreateFundingSourceCommand) (*aggregate.FundingSource, error)
}

type createFundingSourceUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewCreateFundingSourceUsecase(txManager repository.TransactionManager) CreateFundingSourceUsecase {
	return &createFundingSourceUsecaseImpl{
		txManager: txManager,
	}
}

func (u *createFundingSourceUsecaseImpl) Execute(ctx context.Context, cmd command.CreateFundingSourceCommand) (*aggregate.FundingSource, error) {
	source := aggregate.BuildFundingSource(
		cmd.CompanyID,
		cmd.Name,
		valueobject.FundingSourceType(cmd.Type),
		cmd.CurrencyCode,
		cmd.TotalFacilityLimit,
	)

	err := u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		if err := uow.FundingRepo().CreateSource(ctx, source); err != nil {
			return fmt.Errorf("failed to create funding source: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return source, nil
}
