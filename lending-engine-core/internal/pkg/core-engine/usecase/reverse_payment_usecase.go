package usecase

import (
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/application/integration"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

type ReversePaymentUsecase interface {
	Execute(ctx context.Context, paymentID string) error
}

type reversePaymentUsecaseImpl struct {
	txManager repository.TransactionManager
	mapper    *integration.OutboxMapper
}

func NewReversePaymentUsecase(txManager repository.TransactionManager, mapper *integration.OutboxMapper) ReversePaymentUsecase {
	return &reversePaymentUsecaseImpl{
		txManager: txManager,
		mapper:    mapper,
	}
}

func (u *reversePaymentUsecaseImpl) Execute(ctx context.Context, paymentID string) error {
	return u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		payment, err := uow.PaymentRepo().GetByID(ctx, paymentID)
		if err != nil {
			return fmt.Errorf("failed to get payment: %w", err)
		}
		if payment == nil {
			return fmt.Errorf("payment not found")
		}

		if payment.Status != valueobject.PaymentStatusCompleted {
			return fmt.Errorf("%w: payment status is %s", aggregate.ErrPaymentNotReversible, payment.Status)
		}

		account, err := uow.AccountRepo().GetByIDForUpdate(ctx, payment.AccountID)
		if err != nil {
			return fmt.Errorf("failed to lock account: %w", err)
		}
		if account == nil {
			return fmt.Errorf("account not found")
		}

		txns, err := uow.TransactionRepo().ListByPaymentID(ctx, paymentID)
		if err != nil {
			return fmt.Errorf("failed to list payment transactions: %w", err)
		}

		if err := aggregate.CheckPaymentReversible(txns); err != nil {
			return err
		}
		if account.State == valueobject.AccountStateClosed {
			account.State = valueobject.AccountStateActive
		}

		if account.RepaymentStructure == string(valueobject.RepaymentStructureStatement) {
			statements, err := uow.StatementRepo().ListByAccountID(ctx, account.ID)
			if err != nil {
				return fmt.Errorf("failed to list billing statements: %w", err)
			}
			account.ReverseStatementPayment(statements, txns)
			account.LateDetectionStatement(statements, time.Now())

			for i := range statements {
				if err := uow.StatementRepo().Update(ctx, &statements[i]); err != nil {
					return fmt.Errorf("failed to update billing statement: %w", err)
				}
			}
		} else {
			schedules, err := uow.ScheduleRepo().ListByAccountID(ctx, account.ID)
			if err != nil {
				return fmt.Errorf("failed to list schedules: %w", err)
			}
			account.ReverseInstallmentPayment(schedules, txns)
			account.LateDetection(schedules, time.Now())

			for i := range schedules {
				if err := uow.ScheduleRepo().Update(ctx, &schedules[i]); err != nil {
					return fmt.Errorf("failed to update schedule: %w", err)
				}
			}
		}

		reversalTxn := entity.BuildCreditTransaction(
			account.CompanyID,
			account.ID,
			valueobject.EntryTypeDebit,
			valueobject.TransactionTypeReversal,
			payment.Amount,
			account.CurrencyCode,
			fmt.Sprintf("Payment reversal for payment ID %s", payment.ID),
		)
		reversalTxn.PaymentID = &payment.ID
		if err := uow.TransactionRepo().Create(ctx, reversalTxn); err != nil {
			return fmt.Errorf("failed to save reversal transaction: %w", err)
		}
		// Undo each original posting component by component, so every GL account returns to where
		// it was. (One cash-versus-principal entry for the whole payment left interest receivable,
		// penalty income and portfolio wrong for any payment that covered more than principal.)
		for i := range txns {
			entry := aggregate.BuildReversalJournalEntry(account, &txns[i], reversalTxn.ID, reversalTxn.CreatedAt)
			if entry == nil {
				continue
			}
			if err := uow.JournalRepo().Create(ctx, entry); err != nil {
				return fmt.Errorf("failed to post reversal journal entry: %w", err)
			}
		}

		payment.Status = valueobject.PaymentStatusReversed
		payment.UpdatedAt = time.Now()
		if err := uow.PaymentRepo().Update(ctx, payment); err != nil {
			return fmt.Errorf("failed to update payment status: %w", err)
		}

		var principalReversed, interestReversed, penaltyReversed float64
		for _, txn := range txns {
			amt, _ := strconv.ParseFloat(txn.Amount, 64)
			switch txn.TransactionType {
			case valueobject.TransactionTypeRepaymentPrincipal:
				principalReversed += amt
			case valueobject.TransactionTypeRepaymentInterest:
				interestReversed += amt
			case valueobject.TransactionTypeRepaymentPenalty:
				penaltyReversed += amt
			case valueobject.TransactionTypeOverpayment:
				if account.OverpaymentHandling == string(valueobject.OverpaymentPrincipalReduction) {
					principalReversed += amt
				}
			}
		}

		if err := WireReversalFunding(ctx, uow, account, principalReversed); err != nil {
			return fmt.Errorf("failed to wire payment reversal funding: %w", err)
		}

		account.RecordPaymentReversed(
			payment.ID,
			reversalTxn.ID,
			"REV-"+payment.ExternalReference,
			payment.Amount,
			account.CurrencyCode,
			"ADMIN_REVERSAL",
			strconv.FormatFloat(principalReversed, 'f', 2, 64),
			strconv.FormatFloat(interestReversed, 'f', 2, 64),
			strconv.FormatFloat(penaltyReversed, 'f', 2, 64),
			reversalTxn.CreatedAt,
		)

		if err := uow.AccountRepo().Update(ctx, account); err != nil {
			return fmt.Errorf("failed to update account: %w", err)
		}

		if err := dispatchEvents(ctx, uow, u.mapper, account); err != nil {
			return err
		}

		return nil
	})
}
