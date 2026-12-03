package usecase

import (
	"context"
	"fmt"

	"github.com/crediq/core/internal/pkg/core-engine/application/view"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

type ListSchedulesUsecase interface {
	Execute(ctx context.Context, accountID string) ([]view.ScheduleView, error)
}

type listSchedulesUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewListSchedulesUsecase(txManager repository.TransactionManager) ListSchedulesUsecase {
	return &listSchedulesUsecaseImpl{
		txManager: txManager,
	}
}

func (u *listSchedulesUsecaseImpl) Execute(ctx context.Context, accountID string) ([]view.ScheduleView, error) {
	// Validate account exists
	_, err := u.txManager.ReadOnlyUOW().AccountRepo().GetByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	schedules, err := u.txManager.ReadOnlyUOW().ScheduleRepo().ListByAccountID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to list schedules: %w", err)
	}

	res := make([]view.ScheduleView, 0, len(schedules))
	for _, s := range schedules {
		res = append(res, view.ScheduleView{
			ID:                      s.ID,
			InstallmentNumber:       s.InstallmentNumber,
			DueDate:                 s.DueDate,
			OriginalDueDate:         s.OriginalDueDate,
			StartDate:               s.StartDate,
			State:                   string(s.State),
			ExpectedPrincipalAmount: s.ExpectedPrincipalAmt,
			ExpectedInterestAmount:  s.ExpectedInterestAmt,
			ExpectedFeeAmount:       s.ExpectedFeeAmt,
			ExpectedPenaltyAmount:   s.ExpectedPenaltyAmt,
			DuePrincipalAmount:      s.DuePrincipalAmt,
			DueInterestAmount:       s.DueInterestAmt,
			DueFeeAmount:            s.DueFeeAmt,
			DuePenaltyAmount:        s.DuePenaltyAmt,
			PaidPrincipalAmount:     s.PaidPrincipalAmt,
			PaidInterestAmount:      s.PaidInterestAmt,
			PaidFeeAmount:           s.PaidFeeAmt,
			PaidPenaltyAmount:       s.PaidPenaltyAmt,
			DaysPastDue:             s.DaysPastDue,
			LastPenaltyAppliedDate:  s.LastPenaltyAppliedDate,
			LastInterestAppliedDate: s.LastInterestAppliedDate,
			RepaidDate:              s.RepaidDate,
		})
	}

	return res, nil
}
