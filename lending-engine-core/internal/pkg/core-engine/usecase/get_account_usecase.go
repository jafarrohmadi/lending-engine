package usecase

import (
	"context"
	"fmt"

	"github.com/crediq/core/internal/pkg/core-engine/application/view"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

type GetAccountUsecase interface {
	Execute(ctx context.Context, accountID string) (*view.AccountDetailView, error)
}

type getAccountUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewGetAccountUsecase(txManager repository.TransactionManager) GetAccountUsecase {
	return &getAccountUsecaseImpl{
		txManager: txManager,
	}
}

func (u *getAccountUsecaseImpl) Execute(ctx context.Context, accountID string) (*view.AccountDetailView, error) {
	account, err := u.txManager.ReadOnlyUOW().AccountRepo().GetByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	return &view.AccountDetailView{
		ID:                  account.ID,
		CompanyID:           account.CompanyID,
		UserID:              account.UserID,
		State:               string(account.State),
		CurrencyCode:        account.CurrencyCode,
		CreditLimit:         account.CreditLimit,
		OriginalPrincipal:   account.OriginalPrincipal,
		EodBalancePrincipal: account.EodBalancePrincipal,
		NextDueDate:         account.NextDueDate,
		CreatedAt:           account.CreatedAt,
	}, nil
}
