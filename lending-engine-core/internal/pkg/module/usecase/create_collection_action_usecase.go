package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/crediq/core/internal/pkg/module/application/command"
	"github.com/crediq/core/internal/pkg/module/domain/entity"
	"github.com/crediq/core/internal/pkg/module/repository"
	"github.com/oklog/ulid/v2"
)

type CreateCollectionActionUsecase interface {
	Execute(ctx context.Context, cmd command.CreateCollectionActionCommand) (*entity.CollectionAction, error)
}

type createCollectionActionUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewCreateCollectionActionUsecase(tm repository.TransactionManager) CreateCollectionActionUsecase {
	return &createCollectionActionUsecaseImpl{txManager: tm}
}

func (u *createCollectionActionUsecaseImpl) Execute(ctx context.Context, cmd command.CreateCollectionActionCommand) (*entity.CollectionAction, error) {
	var action *entity.CollectionAction

	err := u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		// Verify collection case exists
		_, err := uow.CollectionRepo().GetCaseByID(ctx, cmd.CaseID)
		if err != nil {
			return fmt.Errorf("collection case %s not found: %w", cmd.CaseID, err)
		}

		action = &entity.CollectionAction{
			ID:               ulid.Make().String(),
			CollectionCaseID: cmd.CaseID,
			ActionType:       cmd.ActionType,
			Notes:            cmd.Notes,
			CreatedAt:        time.Now(),
		}

		if err := uow.CollectionRepo().CreateAction(ctx, action); err != nil {
			return fmt.Errorf("failed to create collection action: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return action, nil
}
