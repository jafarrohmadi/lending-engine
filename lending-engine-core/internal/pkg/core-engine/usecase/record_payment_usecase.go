package usecase

import (
	"context"

	"github.com/crediq/core/pkg/contextdecorator"
	"fmt"

	"github.com/crediq/core/internal/pkg/core-engine/application/integration"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/application/command"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/pkg/util/decimal"
)

type RecordPaymentUsecase interface {
	Execute(ctx context.Context, accountID string, cmd command.RecordPaymentCommand) (*aggregate.CreditAccount, error)
}

type recordPaymentUsecaseImpl struct {
	txManager repository.TransactionManager
	mapper    *integration.OutboxMapper
}

func NewRecordPaymentUsecase(txManager repository.TransactionManager, mapper *integration.OutboxMapper) RecordPaymentUsecase {
	return &recordPaymentUsecaseImpl{
		txManager: txManager,
		mapper:    mapper,
	}
}

func (u *recordPaymentUsecaseImpl) Execute(ctx context.Context, accountID string, cmd command.RecordPaymentCommand) (*aggregate.CreditAccount, error) {
	var finalAccount *aggregate.CreditAccount

	err := u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		account, err := uow.AccountRepo().GetByIDForUpdate(ctx, accountID)
		if err != nil {
			return fmt.Errorf("account not found: %w", err)
		}

		switch account.State {
		case valueobject.AccountStatePending, valueobject.AccountStateClosed, valueobject.AccountStateWriteOff, valueobject.AccountStateFrozen:
			return fmt.Errorf("%w: cannot record payment on account in state %s", aggregate.ErrInvalidAccountState, account.State)
		}

		paymentAmt, err := decimal.Parse(cmd.Amount)
		if err != nil || !paymentAmt.IsPositive() {
			return fmt.Errorf("invalid payment amount: %s", cmd.Amount)
		}
		if cmd.CurrencyCode != account.CurrencyCode {
			return fmt.Errorf("%w: payment is in %q but the account is in %q", aggregate.ErrCurrencyMismatch, cmd.CurrencyCode, account.CurrencyCode)
		}

		author := "SYSTEM"
		if userID := contextdecorator.NewContextDecorator().GetUserIDCtx(ctx); userID != "" {
			author = userID
		}
		var remaining decimal.Money
		var transactions []entity.CreditTransaction
		var schedules []entity.InstallmentSchedule

		if account.RepaymentStructure == string(valueobject.RepaymentStructureStatement) {
			statements, err := uow.StatementRepo().ListByAccountID(ctx, accountID)
			if err != nil {
				return fmt.Errorf("failed to get statements: %w", err)
			}

			remaining, transactions = account.ProcessStatementPayment(statements, paymentAmt, author, "Repayment "+cmd.ExternalReference)

			for _, stmt := range statements {
				s := stmt
				if err := uow.StatementRepo().Update(ctx, &s); err != nil {
					return fmt.Errorf("failed to update statement: %w", err)
				}
			}
		} else {
			schedules, err = uow.ScheduleRepo().ListByAccountID(ctx, accountID)
			if err != nil {
				return fmt.Errorf("failed to get schedules: %w", err)
			}

			remaining, transactions = account.ProcessInstallmentPayment(schedules, paymentAmt, author, "Repayment "+cmd.ExternalReference)

			for _, sched := range schedules {
				s := sched
				if err := uow.ScheduleRepo().Update(ctx, &s); err != nil {
					return fmt.Errorf("failed to update schedule: %w", err)
				}
			}
		}

		// The payment row is created first: every ledger transaction below references it,
		// which is what lets a later reversal find the allocations this payment made.
		payment := aggregate.BuildPayment(
			cmd.CompanyID,
			accountID,
			cmd.Amount,
			cmd.CurrencyCode,
			cmd.IdempotencyKey,
			cmd.PaymentMethod,
			cmd.PaymentChannel,
			cmd.ExternalReference,
			cmd.Metadata,
		)
		if err := uow.PaymentRepo().Create(ctx, payment); err != nil {
			return fmt.Errorf("failed to create payment record: %w", err)
		}

		overpaymentTxns, err := account.ApplyOverpayment(remaining, "Repayment "+cmd.ExternalReference)
		if err != nil {
			return err
		}
		transactions = append(transactions, overpaymentTxns...)

		for _, txn := range transactions {
			t := txn
			t.PaymentID = &payment.ID
			if err := uow.TransactionRepo().Create(ctx, &t); err != nil {
				return fmt.Errorf("failed to create transaction record: %w", err)
			}
			if err := PostJournalEntryIfNeeded(ctx, uow, account, &t); err != nil {
				return fmt.Errorf("failed to post journal entry: %w", err)
			}
		}

		if account.RepaymentStructure != string(valueobject.RepaymentStructureStatement) {
			account.CheckForClosure(schedules)
		}

		if err := uow.AccountRepo().Update(ctx, account); err != nil {
			return fmt.Errorf("failed to update account: %w", err)
		}

		totals := amountsByType(transactions)
		principalApplied := sumOf(totals, valueobject.TransactionTypeRepaymentPrincipal)
		interestApplied := sumOf(totals, valueobject.TransactionTypeRepaymentInterest)
		penaltyApplied := sumOf(totals, valueobject.TransactionTypeRepaymentPenalty)
		feeApplied := sumOf(totals, valueobject.TransactionTypeRepaymentFee)

		// Only the part of an overpayment that reduced principal goes back to the funders; an excess
		// held as an advance (OVERPAYMENT_ADVANCE) is not principal.
		totalPrincipalRepaid := principalApplied
		if account.OverpaymentHandling == string(valueobject.OverpaymentPrincipalReduction) {
			totalPrincipalRepaid = totalPrincipalRepaid.Add(sumOf(totals, valueobject.TransactionTypeOverpayment))
		}

		if err := WireRepaymentFunding(ctx, uow, account, totalPrincipalRepaid); err != nil {
			return fmt.Errorf("failed to wire repayment funding: %w", err)
		}

		account.RecordRepaymentApplied(
			payment.ID,
			payment.Amount,
			payment.CurrencyCode,
			payment.CreatedAt,
			payment.PaymentMethod,
			decimal.FormatScale(principalApplied, 2),
			decimal.FormatScale(interestApplied, 2),
			decimal.FormatScale(penaltyApplied, 2),
			decimal.FormatScale(feeApplied, 2),
			payment.ExternalReference,
			"FULL_SETTLEMENT",
		)

		if err := dispatchEvents(ctx, uow, u.mapper, account); err != nil {
			return err
		}

		finalAccount = account
		return nil
	})

	if err != nil {
		return nil, err
	}

	return finalAccount, nil
}
