package usecase

import (
	"context"
	"fmt"

	"github.com/crediq/core/internal/pkg/core-engine/application/command"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

type CreateTransactionUsecase interface {
	Execute(ctx context.Context, cmd command.CreateTransactionCommand) (*entity.CreditTransaction, error)
}

type createTransactionUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewCreateTransactionUsecase(txManager repository.TransactionManager) CreateTransactionUsecase {
	return &createTransactionUsecaseImpl{
		txManager: txManager,
	}
}

func (u *createTransactionUsecaseImpl) Execute(ctx context.Context, cmd command.CreateTransactionCommand) (*entity.CreditTransaction, error) {
	txn := entity.BuildCreditTransaction(
		cmd.CompanyID,
		cmd.AccountID,
		valueobject.EntryType(cmd.EntryType),
		valueobject.TransactionType(cmd.TransactionType),
		cmd.Amount,
		cmd.CurrencyCode,
		cmd.Description,
	)

	err := u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		account, err := uow.AccountRepo().GetByIDForUpdate(ctx, cmd.AccountID)
		if err != nil {
			return fmt.Errorf("account not found: %w", err)
		}
		if account == nil {
			return fmt.Errorf("account not found")
		}
		if err := account.ValidateManualTransaction(txn.EntryType, txn.TransactionType, txn.Amount, txn.CurrencyCode); err != nil {
			return err
		}
		if err := uow.TransactionRepo().Create(ctx, txn); err != nil {
			return fmt.Errorf("failed to create transaction: %w", err)
		}
		if err := PostJournalEntryIfNeeded(ctx, uow, account, txn); err != nil {
			return fmt.Errorf("failed to post journal entry: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return txn, nil
}
