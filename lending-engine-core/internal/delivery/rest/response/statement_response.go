package response

import (
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
)

type StatementResponse struct {
	ID                     string     `json:"id"`
	StatementDate          time.Time  `json:"statement_date"`
	DueDate                time.Time  `json:"due_date"`
	State                  string     `json:"state"`
	PreviousBalance        string     `json:"previous_balance"`
	TotalTransactions      string     `json:"total_transactions"`
	TotalPayments          string     `json:"total_payments"`
	TotalFees              string     `json:"total_fees"`
	TotalInterest          string     `json:"total_interest"`
	TotalPenalties         string     `json:"total_penalties"`
	ClosingBalance         string     `json:"closing_balance"`
	MinimumPaymentDue      string     `json:"minimum_payment_due"`
	DuePrincipalAmount     string     `json:"due_principal_amount"`
	DueInterestAmount      string     `json:"due_interest_amount"`
	DueFeeAmount           string     `json:"due_fee_amount"`
	DuePenaltyAmount       string     `json:"due_penalty_amount"`
	PaidPrincipalAmount    string     `json:"paid_principal_amount"`
	PaidInterestAmount     string     `json:"paid_interest_amount"`
	PaidFeeAmount          string     `json:"paid_fee_amount"`
	PaidPenaltyAmount      string     `json:"paid_penalty_amount"`
	DaysPastDue            int        `json:"days_past_due"`
	LastPenaltyAppliedDate *time.Time `json:"last_penalty_applied_date,omitempty"`
}

func BuildStatementResponse(s entity.BillingStatement) StatementResponse {
	return StatementResponse{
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
	}
}

func BuildStatementListResponse(ss []entity.BillingStatement) []StatementResponse {
	res := make([]StatementResponse, 0, len(ss))
	for _, s := range ss {
		res = append(res, BuildStatementResponse(s))
	}
	return res
}
