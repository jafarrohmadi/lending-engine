package usecase

import (
	"context"
	"fmt"

	"github.com/crediq/core/internal/pkg/core-engine/application/view"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

type ListStatementsUsecase interface {
	Execute(ctx context.Context, accountID string) ([]view.StatementView, error)
}

type listStatementsUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewListStatementsUsecase(txManager repository.TransactionManager) ListStatementsUsecase {
	return &listStatementsUsecaseImpl{
		txManager: txManager,
	}
}

func (u *listStatementsUsecaseImpl) Execute(ctx context.Context, accountID string) ([]view.StatementView, error) {
	_, err := u.txManager.ReadOnlyUOW().AccountRepo().GetByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	statements, err := u.txManager.ReadOnlyUOW().StatementRepo().ListByAccountID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to list statements: %w", err)
	}

	res := make([]view.StatementView, 0, len(statements))
	for _, s := range statements {
		res = append(res, view.StatementView{
			ID:                     s.ID,
			StatementDate:          s.StatementDate,
			DueDate:                s.DueDate,
			State:                  string(s.State),
			PreviousBalance:        s.PreviousBalance,
			TotalTransactions:      s.TotalTransactions,
			TotalPayments:          s.TotalPayments,
			TotalFees:              s.TotalFees,
			TotalInterest:          s.TotalInterest,
			TotalPenalties:         s.TotalPenalties,
			ClosingBalance:         s.ClosingBalance,
			MinimumPaymentDue:      s.MinimumPaymentDue,
			DuePrincipalAmount:     s.DuePrincipalAmt,
			DueInterestAmount:      s.DueInterestAmt,
			DueFeeAmount:           s.DueFeeAmt,
			DuePenaltyAmount:       s.DuePenaltyAmt,
			PaidPrincipalAmount:    s.PaidPrincipalAmt,
			PaidInterestAmount:     s.PaidInterestAmt,
			PaidFeeAmount:          s.PaidFeeAmt,
			PaidPenaltyAmount:      s.PaidPenaltyAmt,
			DaysPastDue:            s.DaysPastDue,
			LastPenaltyAppliedDate: s.LastPenaltyAppliedDate,
		})
	}

	return res, nil
}
