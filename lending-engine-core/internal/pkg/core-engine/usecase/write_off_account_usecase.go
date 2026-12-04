package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/application/integration"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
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

func (u *writeOffAccountUsecaseImpl) Execute(ctx context.Context, accountID string) (*response.AccountResponse, error) {
	var finalAccount *response.AccountResponse
	err := u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		account, err := uow.AccountRepo().GetByIDForUpdate(ctx, accountID)
		if err != nil {
			return fmt.Errorf("failed to get account: %w", err)
		}

		if err := aggregate.CanWriteOffManual(account.State); err != nil {
			return fmt.Errorf("failed to write off account: %w", err)
		}

		// Everything outstanding is written off (F-22): the schedules or statements are cleared,
		// and the interest the ledger recognised and was not paid is taken out of receivables.
		var schedules []entity.InstallmentSchedule
		var statements []entity.BillingStatement
		if account.RepaymentStructure == string(valueobject.RepaymentStructureStatement) {
			if statements, err = uow.StatementRepo().ListByAccountID(ctx, account.ID); err != nil {
				return fmt.Errorf("failed to get statements: %w", err)
			}
		} else if schedules, err = uow.ScheduleRepo().ListByAccountID(ctx, account.ID); err != nil {
			return fmt.Errorf("failed to get schedules: %w", err)
		}
		txns, err := uow.TransactionRepo().ListByAccountID(ctx, account.ID)
		if err != nil {
			return fmt.Errorf("failed to list transactions: %w", err)
		}

		writeOffTxns, err := account.WriteOff(schedules, statements, RecognizedInterest(txns), time.Now())
		if err != nil {
			return fmt.Errorf("failed to write off account: %w", err)
		}
		if err := saveWriteOff(ctx, uow, account, writeOffTxns, schedules, statements); err != nil {
			return err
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
