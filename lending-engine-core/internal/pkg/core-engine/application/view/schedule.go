package view

import "time"

type ScheduleView struct {
	ID                      string
	InstallmentNumber       int
	DueDate                 time.Time
	OriginalDueDate         time.Time
	StartDate               *time.Time
	State                   string
	ExpectedPrincipalAmount string
	ExpectedInterestAmount  string
	ExpectedFeeAmount       string
	ExpectedPenaltyAmount   string
	DuePrincipalAmount      string
	DueInterestAmount       string
	DueFeeAmount            string
	DuePenaltyAmount        string
	PaidPrincipalAmount     string
	PaidInterestAmount      string
	PaidFeeAmount           string
	PaidPenaltyAmount       string
	DaysPastDue             int
	LastPenaltyAppliedDate  *time.Time
	LastInterestAppliedDate *time.Time
	RepaidDate              *time.Time
}
