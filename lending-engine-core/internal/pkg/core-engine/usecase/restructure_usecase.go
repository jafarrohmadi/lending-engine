package usecase

import (
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"context"
	"fmt"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/application/integration"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/pkg/util/decimal"
)

type RestructureUsecase interface {
	Execute(ctx context.Context, accountID string, newRate string, newInstallments int, restructureFee string, reamortizationStrategy string, restructureFeeHandling string) error
}

type restructureUsecaseImpl struct {
	txManager repository.TransactionManager
	mapper    *integration.OutboxMapper
}

func NewRestructureUsecase(txManager repository.TransactionManager, mapper *integration.OutboxMapper) RestructureUsecase {
	return &restructureUsecaseImpl{
		txManager: txManager,
		mapper:    mapper,
	}
}

func (u *restructureUsecaseImpl) Execute(ctx context.Context, accountID string, newRate string, newInstallments int, restructureFee string, reamortizationStrategy string, restructureFeeHandling string) error {
	return u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		account, err := uow.AccountRepo().GetByIDForUpdate(ctx, accountID)
		if err != nil {
			return fmt.Errorf("account not found: %w", err)
		}
		if account == nil {
			return fmt.Errorf("account not found")
		}

		schedules, err := uow.ScheduleRepo().ListByAccountID(ctx, accountID)
		if err != nil {
			return fmt.Errorf("failed to get schedules: %w", err)
		}

		if err := aggregate.ValidateRestructureOverrides(reamortizationStrategy, restructureFeeHandling); err != nil {
			return err
		}
		if reamortizationStrategy != "" {
			account.ReamortizationStrategy = reamortizationStrategy
		}
		if restructureFeeHandling != "" {
			account.RestructureFeeHandling = restructureFeeHandling
		}

		now := time.Now()
		newSchedules, err := account.Restructure(schedules, now, newRate, newInstallments, restructureFee)
		if err != nil {
			return err
		}

		// Save fee charge transaction if a positive restructure fee is specified
		if feeVal := decimal.Round4(decimal.ParseOrZero(restructureFee)); feeVal.IsPositive() {
			feeTxn := entity.BuildCreditTransaction(
				account.CompanyID,
				account.ID,
				valueobject.EntryTypeDebit,
				valueobject.TransactionTypeFeeCharge,
				restructureFee,
				account.CurrencyCode,
				"Restructure Fee Charge",
			)
			if err := uow.TransactionRepo().Create(ctx, feeTxn); err != nil {
				return fmt.Errorf("failed to create restructure fee transaction: %w", err)
			}
			if err := PostJournalEntryIfNeeded(ctx, uow, account, feeTxn); err != nil {
				return fmt.Errorf("failed to post restructure fee journal entry: %w", err)
			}
		}

		// Update old schedules
		for _, s := range schedules {
			sched := s
			if err := uow.ScheduleRepo().Update(ctx, &sched); err != nil {
				return fmt.Errorf("failed to update schedule: %w", err)
			}
		}

		// Save new schedules
		for _, s := range newSchedules {
			sched := s
			if err := uow.ScheduleRepo().Create(ctx, &sched); err != nil {
				return fmt.Errorf("failed to save new schedule: %w", err)
			}
		}

		// Save account
		if err := uow.AccountRepo().Update(ctx, account); err != nil {
			return fmt.Errorf("failed to update account: %w", err)
		}

		if err := dispatchEvents(ctx, uow, u.mapper, account); err != nil {
			return err
		}

		return nil
	})
}
