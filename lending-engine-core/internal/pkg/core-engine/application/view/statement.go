package view

import "time"

type StatementView struct {
	ID                     string
	StatementDate          time.Time
	DueDate                time.Time
	State                  string
	PreviousBalance        string
	TotalTransactions      string
	TotalPayments          string
	TotalFees              string
	TotalInterest          string
	TotalPenalties         string
	ClosingBalance         string
	MinimumPaymentDue      string
	DuePrincipalAmount     string
	DueInterestAmount      string
	DueFeeAmount           string
	DuePenaltyAmount       string
	PaidPrincipalAmount    string
	PaidInterestAmount     string
	PaidFeeAmount          string
	PaidPenaltyAmount      string
	DaysPastDue            int
	LastPenaltyAppliedDate *time.Time
}
