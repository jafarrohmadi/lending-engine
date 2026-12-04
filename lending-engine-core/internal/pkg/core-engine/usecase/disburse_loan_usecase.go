package usecase

import (
	"context"

	"github.com/crediq/core/pkg/contextdecorator"
	"fmt"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/application/integration"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/delivery/rest/request"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/pkg/util/decimal"
)

type DisburseLoanUsecase interface {
	Execute(ctx context.Context, accountID string, req request.DisburseLoanRequest) (*response.AccountResponse, error)
}

type disburseLoanUsecaseImpl struct {
	txManager repository.TransactionManager
	mapper    *integration.OutboxMapper
}

func NewDisburseLoanUsecase(txManager repository.TransactionManager, mapper *integration.OutboxMapper) DisburseLoanUsecase {
	return &disburseLoanUsecaseImpl{
		txManager: txManager,
		mapper:    mapper,
	}
}

func (u *disburseLoanUsecaseImpl) Execute(ctx context.Context, accountID string, req request.DisburseLoanRequest) (*response.AccountResponse, error) {
	var finalAccount *aggregate.CreditAccount

	err := u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		account, err := uow.AccountRepo().GetByIDForUpdate(ctx, accountID)
		if err != nil {
			return fmt.Errorf("account not found: %w", err)
		}

		now := time.Now()
		author := "SYSTEM"
		if userID := contextdecorator.NewContextDecorator().GetUserIDCtx(ctx); userID != "" {
			author = userID
		}

		transaction, schedules, err := account.Disburse(now, author)
		if err != nil {
			return err
		}

		for _, sched := range schedules {
			s := sched
			if err := uow.ScheduleRepo().Create(ctx, &s); err != nil {
				return fmt.Errorf("failed to save schedule: %w", err)
			}
		}
		if len(schedules) > 0 {
			account.UpdateDueAmounts(schedules)
		}

		if transaction != nil {
			if err := uow.TransactionRepo().Create(ctx, transaction); err != nil {
				return fmt.Errorf("failed to save transaction: %w", err)
			}
			if err := PostJournalEntryIfNeeded(ctx, uow, account, transaction); err != nil {
				return fmt.Errorf("failed to post journal entry: %w", err)
			}
			disburseAmt := decimal.ParseOrZero(transaction.Amount)
			if err := WireDisbursementFunding(ctx, uow, account, disburseAmt); err != nil {
				return fmt.Errorf("failed to wire disbursement funding: %w", err)
			}
		}

		if err := uow.AccountRepo().Update(ctx, account); err != nil {
			return fmt.Errorf("failed to update account: %w", err)
		}

		if err := dispatchEvents(ctx, uow, u.mapper, account); err != nil {
			return err
		}

		finalAccount = account
		return nil
	})

	if err != nil {
		return nil, err
	}

	return &response.AccountResponse{
		ID:                  finalAccount.ID,
		CompanyID:           finalAccount.CompanyID,
		State:               string(finalAccount.State),
		EodBalancePrincipal: finalAccount.EodBalancePrincipal,
	}, nil
}
