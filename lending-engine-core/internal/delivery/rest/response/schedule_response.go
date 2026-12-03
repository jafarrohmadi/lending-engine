package response

import (
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
)

type ScheduleResponse struct {
	ID                      string     `json:"id"`
	InstallmentNumber       int        `json:"installment_number"`
	DueDate                 time.Time  `json:"due_date"`
	OriginalDueDate         time.Time  `json:"original_due_date"`
	StartDate               *time.Time `json:"start_date,omitempty"`
	State                   string     `json:"state"`
	ExpectedPrincipalAmount string     `json:"expected_principal_amount"`
	ExpectedInterestAmount  string     `json:"expected_interest_amount"`
	ExpectedFeeAmount       string     `json:"expected_fee_amount"`
	ExpectedPenaltyAmount   string     `json:"expected_penalty_amount"`
	DuePrincipalAmount      string     `json:"due_principal_amount"`
	DueInterestAmount       string     `json:"due_interest_amount"`
	DueFeeAmount            string     `json:"due_fee_amount"`
	DuePenaltyAmount        string     `json:"due_penalty_amount"`
	PaidPrincipalAmount     string     `json:"paid_principal_amount"`
	PaidInterestAmount      string     `json:"paid_interest_amount"`
	PaidFeeAmount           string     `json:"paid_fee_amount"`
	PaidPenaltyAmount       string     `json:"paid_penalty_amount"`
	DaysPastDue             int        `json:"days_past_due"`
	LastPenaltyAppliedDate  *time.Time `json:"last_penalty_applied_date,omitempty"`
	LastInterestAppliedDate *time.Time `json:"last_interest_applied_date,omitempty"`
	RepaidDate              *time.Time `json:"repaid_date,omitempty"`
}

func BuildScheduleResponse(s entity.InstallmentSchedule) ScheduleResponse {
	return ScheduleResponse{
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
	}
}

func BuildScheduleListResponse(ss []entity.InstallmentSchedule) []ScheduleResponse {
	res := make([]ScheduleResponse, 0, len(ss))
	for _, s := range ss {
		res = append(res, BuildScheduleResponse(s))
	}
	return res
}
