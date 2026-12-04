package usecase

import (
	"context"
	"fmt"

	"github.com/crediq/core/internal/pkg/core-engine/application/integration"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/pkg/util/decimal"
)

type DrawdownUsecase interface {
	Authorize(ctx context.Context, accountID string, amount float64) (string, error)
	Settle(ctx context.Context, accountID string, drawdownID string, amount float64) error
}

type drawdownUsecaseImpl struct {
	txManager repository.TransactionManager
	mapper    *integration.OutboxMapper
}

func NewDrawdownUsecase(txManager repository.TransactionManager, mapper *integration.OutboxMapper) DrawdownUsecase {
	return &drawdownUsecaseImpl{
		txManager: txManager,
		mapper:    mapper,
	}
}

func (u *drawdownUsecaseImpl) Authorize(ctx context.Context, accountID string, amount float64) (string, error) {
	var drawdownID string
	err := u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		account, err := uow.AccountRepo().GetByIDForUpdate(ctx, accountID)
		if err != nil {
			return fmt.Errorf("failed to lock account: %w", err)
		}
		if account == nil {
			return fmt.Errorf("account not found")
		}

		drawdown, err := account.AuthorizeDrawdown(amount)
		if err != nil {
			return err
		}
		drawdownID = drawdown.ID
		if err := uow.DrawdownRepo().Create(ctx, drawdown); err != nil {
			return fmt.Errorf("failed to save drawdown: %w", err)
		}

		if err := uow.AccountRepo().Update(ctx, account); err != nil {
			return fmt.Errorf("failed to update account: %w", err)
		}

		// Emit Outbox event
		payload := fmt.Sprintf(`{"drawdown_id":"%s","account_id":"%s","amount":%.2f,"status":"AUTHORIZED"}`, drawdownID, account.ID, amount)
		event := repository.BuildOutboxEvent(
			account.CompanyID,
			repository.OutboxAggregateAccount,
			account.ID,
			"ACCOUNT_DRAWDOWN_AUTHORIZED",
			payload,
		)
		if err := uow.OutboxRepo().Create(ctx, event); err != nil {
			return fmt.Errorf("failed to save outbox event: %w", err)
		}

		return nil
	})

	return drawdownID, err
}

func (u *drawdownUsecaseImpl) Settle(ctx context.Context, accountID string, drawdownID string, amount float64) error {
	return u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		account, err := uow.AccountRepo().GetByIDForUpdate(ctx, accountID)
		if err != nil {
			return fmt.Errorf("failed to lock account: %w", err)
		}
		if account == nil {
			return fmt.Errorf("account not found")
		}

		// The authorization must exist for this account, still be open, and cover the amount.
		drawdown, err := uow.DrawdownRepo().GetByIDForUpdate(ctx, account.CompanyID, account.ID, drawdownID)
		if err != nil {
			return err
		}
		txn, err := account.SettleDrawdown(drawdown, amount)
		if err != nil {
			return err
		}
		if err := uow.DrawdownRepo().Update(ctx, drawdown); err != nil {
			return fmt.Errorf("failed to update drawdown: %w", err)
		}

		if err := uow.TransactionRepo().Create(ctx, txn); err != nil {
			return fmt.Errorf("failed to save transaction: %w", err)
		}

		// Post Double-Entry Journal if needed
		if err := PostJournalEntryIfNeeded(ctx, uow, account, txn); err != nil {
			return fmt.Errorf("failed to post journal entry: %w", err)
		}

		// Wire funding sources
		disburseAmt := decimal.ParseDecimal(txn.Amount)
		if err := WireDisbursementFunding(ctx, uow, account, disburseAmt); err != nil {
			return fmt.Errorf("failed to wire disbursement funding: %w", err)
		}

		if err := uow.AccountRepo().Update(ctx, account); err != nil {
			return fmt.Errorf("failed to update account: %w", err)
		}

		if err := dispatchEvents(ctx, uow, u.mapper, account); err != nil {
			return err
		}

		return nil
	})
}
