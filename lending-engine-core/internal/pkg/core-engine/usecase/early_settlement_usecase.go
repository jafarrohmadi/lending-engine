package usecase

import (
	"math"
	"github.com/crediq/core/pkg/util/decimal"
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/crediq/core/pkg/contextdecorator"

	"github.com/crediq/core/internal/pkg/core-engine/application/integration"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

type EarlySettlementQuoteResponse struct {
	PrincipalOutstanding  string `json:"principal_outstanding"`
	InterestOutstanding   string `json:"interest_outstanding"`
	FeesOutstanding       string `json:"fees_outstanding"`
	PenaltiesOutstanding  string `json:"penalties_outstanding"`
	InterestWaiver        string `json:"interest_waiver"`
	TotalSettlementAmount string `json:"total_settlement_amount"`
}

type EarlySettlementUsecase interface {
	GetQuote(ctx context.Context, accountID string) (*EarlySettlementQuoteResponse, error)
	// Execute settles the account for the current quote. amount is what the caller says was paid; it
	// must equal the quote total, otherwise the account is not closed.
	Execute(ctx context.Context, accountID string, companyID, idempotencyKey, amount, method, channel, ref string) error
}

type earlySettlementUsecaseImpl struct {
	txManager repository.TransactionManager
	mapper    *integration.OutboxMapper
}

func NewEarlySettlementUsecase(txManager repository.TransactionManager, mapper *integration.OutboxMapper) EarlySettlementUsecase {
	return &earlySettlementUsecaseImpl{
		txManager: txManager,
		mapper:    mapper,
	}
}

func (u *earlySettlementUsecaseImpl) GetQuote(ctx context.Context, accountID string) (*EarlySettlementQuoteResponse, error) {
	var resp *EarlySettlementQuoteResponse
	err := u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		account, err := uow.AccountRepo().GetByID(ctx, accountID)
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

		// Interest is charged only as far as it has been earned today (F-16); the rest is waived.
		p, i, f, pen, w, tot := account.GenerateEarlySettlementQuote(schedules, time.Now())

		resp = &EarlySettlementQuoteResponse{
			PrincipalOutstanding:  strconv.FormatFloat(p, 'f', 4, 64),
			InterestOutstanding:   strconv.FormatFloat(i, 'f', 4, 64),
			FeesOutstanding:       strconv.FormatFloat(f, 'f', 4, 64),
			PenaltiesOutstanding:  strconv.FormatFloat(pen, 'f', 4, 64),
			InterestWaiver:        strconv.FormatFloat(w, 'f', 4, 64),
			TotalSettlementAmount: strconv.FormatFloat(tot, 'f', 4, 64),
		}
		return nil
	})

	return resp, err
}

func (u *earlySettlementUsecaseImpl) Execute(ctx context.Context, accountID string, companyID, idempotencyKey, amount, method, channel, ref string) error {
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

		now := time.Now()
		_, _, _, _, _, totalQuoteAmt := account.GenerateEarlySettlementQuote(schedules, now)
		if totalQuoteAmt <= 0 {
			return fmt.Errorf("nothing to settle: outstanding balance is 0")
		}
		// The caller states what they paid. Closing the account for a different figure would leave
		// the books and the cash disagreeing.
		paid := decimal.ParseDecimal(amount)
		if math.Abs(paid-totalQuoteAmt) > 0.0001 {
			return fmt.Errorf("%w: paid %s, settlement quote is %s", aggregate.ErrSettlementAmountMismatch, amount, strconv.FormatFloat(totalQuoteAmt, 'f', 4, 64))
		}

		author := "SYSTEM"
		if userID := contextdecorator.NewContextDecorator().GetUserIDCtx(ctx); userID != "" {
			author = userID
		}

		existing, err := uow.TransactionRepo().ListByAccountID(ctx, accountID)
		if err != nil {
			return fmt.Errorf("failed to list transactions: %w", err)
		}

		transactions, err := account.ExecuteEarlySettlement(schedules, now, RecognizedInterest(existing), author)
		if err != nil {
			return err
		}

		// Create Payment record
		payment := aggregate.BuildPayment(
			companyID,
			accountID,
			strconv.FormatFloat(totalQuoteAmt, 'f', 4, 64),
			account.CurrencyCode,
			idempotencyKey,
			method,
			channel,
			ref,
			nil,
		)
		if err := uow.PaymentRepo().Create(ctx, payment); err != nil {
			return fmt.Errorf("failed to create payment record: %w", err)
		}

		// Save transactions and post journals
		for _, txn := range transactions {
			t := txn
			// The catch-up interest recognition is income, not part of the payment.
			if t.TransactionType != valueobject.TransactionTypeInterestAccrual {
				t.PaymentID = &payment.ID
			}
			if err := uow.TransactionRepo().Create(ctx, &t); err != nil {
				return fmt.Errorf("failed to save transaction: %w", err)
			}
			if err := PostJournalEntryIfNeeded(ctx, uow, account, &t); err != nil {
				return fmt.Errorf("failed to post journal entry: %w", err)
			}
		}

		// Save schedules
		for _, s := range schedules {
			sched := s
			if err := uow.ScheduleRepo().Update(ctx, &sched); err != nil {
				return fmt.Errorf("failed to update schedule: %w", err)
			}
		}

		// Update account
		if err := uow.AccountRepo().Update(ctx, account); err != nil {
			return fmt.Errorf("failed to update account: %w", err)
		}

		var principalApplied, interestApplied, penaltyApplied, feeApplied float64
		for _, txn := range transactions {
			amt, _ := strconv.ParseFloat(txn.Amount, 64)
			switch txn.TransactionType {
			case valueobject.TransactionTypeRepaymentPrincipal:
				principalApplied += amt
			case valueobject.TransactionTypeRepaymentInterest:
				interestApplied += amt
			case valueobject.TransactionTypeRepaymentPenalty:
				penaltyApplied += amt
			case valueobject.TransactionTypeRepaymentFee:
				feeApplied += amt
			}
		}

		if err := WireRepaymentFunding(ctx, uow, account, principalApplied); err != nil {
			return fmt.Errorf("failed to wire early settlement repayment funding: %w", err)
		}

		account.RecordRepaymentApplied(
			payment.ID,
			payment.Amount,
			payment.CurrencyCode,
			payment.CreatedAt,
			payment.PaymentMethod,
			strconv.FormatFloat(principalApplied, 'f', 2, 64),
			strconv.FormatFloat(interestApplied, 'f', 2, 64),
			strconv.FormatFloat(penaltyApplied, 'f', 2, 64),
			strconv.FormatFloat(feeApplied, 'f', 2, 64),
			payment.ExternalReference,
			"EARLY_SETTLEMENT",
		)

		if err := dispatchEvents(ctx, uow, u.mapper, account); err != nil {
			return err
		}

		return nil
	})
}
