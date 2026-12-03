package usecase

import (
	"context"
	"fmt"

	"github.com/crediq/core/internal/pkg/module/application/command"
	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/crediq/core/internal/pkg/module/repository"
)

type CreateCollectionCaseUsecase interface {
	Execute(ctx context.Context, cmd command.CreateCollectionCaseCommand) (*aggregate.CollectionCase, error)
}

type createCollectionCaseUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewCreateCollectionCaseUsecase(tm repository.TransactionManager) CreateCollectionCaseUsecase {
	return &createCollectionCaseUsecaseImpl{
		txManager: tm,
	}
}

func (u *createCollectionCaseUsecaseImpl) Execute(ctx context.Context, cmd command.CreateCollectionCaseCommand) (*aggregate.CollectionCase, error) {
	cCase := aggregate.BuildCollectionCase(
		cmd.CompanyID,
		cmd.AccountID,
		cmd.DPDBucket,
		cmd.AssignedAmount,
		cmd.AssignedAgentID,
	)
	err := u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		return uow.CollectionRepo().CreateCase(ctx, cCase)
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create collection case: %w", err)
	}

	return cCase, nil
}
