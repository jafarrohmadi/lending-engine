package usecase

import (
	"context"
	"fmt"

	"github.com/crediq/core/internal/pkg/core-engine/application/view"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

type ListTransactionsUsecase interface {
	Execute(ctx context.Context, accountID string) ([]view.TransactionView, error)
}

type listTransactionsUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewListTransactionsUsecase(txManager repository.TransactionManager) ListTransactionsUsecase {
	return &listTransactionsUsecaseImpl{
		txManager: txManager,
	}
}

func (u *listTransactionsUsecaseImpl) Execute(ctx context.Context, accountID string) ([]view.TransactionView, error) {
	_, err := u.txManager.ReadOnlyUOW().AccountRepo().GetByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	txns, err := u.txManager.ReadOnlyUOW().TransactionRepo().ListByAccountID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to list transactions: %w", err)
	}

	res := make([]view.TransactionView, 0, len(txns))
	for _, txn := range txns {
		res = append(res, view.TransactionView{
			ID:              txn.ID,
			CompanyID:       txn.CompanyID,
			AccountID:       txn.AccountID,
			EntryType:       string(txn.EntryType),
			TransactionType: string(txn.TransactionType),
			Amount:          txn.Amount,
			CurrencyCode:    txn.CurrencyCode,
			CreatedBy:       txn.CreatedBy,
			CreatedAt:       txn.CreatedAt,
		})
	}

	return res, nil
}
