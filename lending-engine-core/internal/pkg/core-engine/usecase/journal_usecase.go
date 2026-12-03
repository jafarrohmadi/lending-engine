package usecase

import (
	"context"
	"fmt"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/repository"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
)

type JournalUsecase interface {
	ListJournalEntries(ctx context.Context, companyID string, accountID string) ([]entity.JournalEntry, error)
}

type journalUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewJournalUsecase(txManager repository.TransactionManager) JournalUsecase {
	return &journalUsecaseImpl{
		txManager: txManager,
	}
}

func (u *journalUsecaseImpl) ListJournalEntries(ctx context.Context, companyID string, accountID string) ([]entity.JournalEntry, error) {
	var entries []entity.JournalEntry
	err := u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		var listErr error
		entries, listErr = uow.JournalRepo().List(ctx, companyID, accountID)
		return listErr
	})
	return entries, err
}

func PostJournalEntryIfNeeded(ctx context.Context, uow repository.UnitOfWork, account *aggregate.CreditAccount, txn *entity.CreditTransaction) error {
	entry := aggregate.BuildJournalEntryIfNeeded(account, txn)
	if entry == nil {
		return nil
	}
	if err := uow.JournalRepo().Create(ctx, entry); err != nil {
		return fmt.Errorf("failed to create journal entry: %w", err)
	}
	return nil
}
