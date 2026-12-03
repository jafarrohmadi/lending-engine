package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/application/integration"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

type WriteOffAccountUsecase interface {
	Execute(ctx context.Context, accountID string) (*response.AccountResponse, error)
}

type writeOffAccountUsecaseImpl struct {
	txManager repository.TransactionManager
	mapper    *integration.OutboxMapper
}

func NewWriteOffAccountUsecase(txManager repository.TransactionManager, mapper *integration.OutboxMapper) WriteOffAccountUsecase {
	return &writeOffAccountUsecaseImpl{
		txManager: txManager,
		mapper:    mapper,
	}
}

const txnDescManualWriteOff = "Manual account write-off"

func (u *writeOffAccountUsecaseImpl) Execute(ctx context.Context, accountID string) (*response.AccountResponse, error) {
	var finalAccount *response.AccountResponse
	err := u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		account, err := uow.AccountRepo().GetByIDForUpdate(ctx, accountID)
		if err != nil {
			return fmt.Errorf("failed to get account: %w", err)
		}

		now := time.Now()
		duePrincipal := account.DuePrincipal

		if err := account.WriteOff(now); err != nil {
			return fmt.Errorf("failed to write off account: %w", err)
		}

		// Create write-off transaction
		writeOffTxn := entity.BuildCreditTransaction(
			account.CompanyID,
			account.ID,
			valueobject.EntryTypeDebit,
			valueobject.TransactionTypeWriteOff,
			duePrincipal,
			account.CurrencyCode,
			txnDescManualWriteOff,
		)
		if err := uow.TransactionRepo().Create(ctx, writeOffTxn); err != nil {
			return fmt.Errorf("failed to save write off transaction: %w", err)
		}
		if err := PostJournalEntryIfNeeded(ctx, uow, account, writeOffTxn); err != nil {
			return fmt.Errorf("failed to post journal entry: %w", err)
		}

		if err := uow.AccountRepo().Update(ctx, account); err != nil {
			return fmt.Errorf("failed to update account: %w", err)
		}

		if err := dispatchEvents(ctx, uow, u.mapper, account); err != nil {
			return err
		}

		finalAccount = response.BuildAccountResponse(account)
		return nil
	})

	if err != nil {
		return nil, err
	}
	return finalAccount, nil
}
