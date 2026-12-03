package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

type FreezeAccountUsecase interface {
	Execute(ctx context.Context, accountID string, unfreeze bool) (*response.AccountResponse, error)
}

type freezeAccountUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewFreezeAccountUsecase(txManager repository.TransactionManager) FreezeAccountUsecase {
	return &freezeAccountUsecaseImpl{
		txManager: txManager,
	}
}

func (u *freezeAccountUsecaseImpl) Execute(ctx context.Context, accountID string, unfreeze bool) (*response.AccountResponse, error) {
	var finalAccount *response.AccountResponse
	err := u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		account, err := uow.AccountRepo().GetByIDForUpdate(ctx, accountID)
		if err != nil {
			return fmt.Errorf("failed to get account: %w", err)
		}

		now := time.Now()
		if unfreeze {
			if err := account.Unfreeze(now); err != nil {
				return fmt.Errorf("failed to unfreeze account: %w", err)
			}
		} else {
			if err := account.Freeze(now); err != nil {
				return fmt.Errorf("failed to freeze account: %w", err)
			}
		}

		if err := uow.AccountRepo().Update(ctx, account); err != nil {
			return fmt.Errorf("failed to update account: %w", err)
		}

		finalAccount = response.BuildAccountResponse(account)
		return nil
	})

	if err != nil {
		return nil, err
	}
	return finalAccount, nil
}
