package entity

import (
	"strconv"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	// InstallmentSchedule represents the installment_schedules table.
)

type InstallmentSchedule struct {
	ID                      string                    `db:"id" json:"id"`
	CompanyID               string                    `db:"company_id" json:"company_id"`
	AccountID               string                    `db:"account_id" json:"account_id"`
	InstallmentNumber       int                       `db:"installment_number" json:"installment_number"`
	DueDate                 time.Time                 `db:"due_date" json:"due_date"`
	OriginalDueDate         time.Time                 `db:"original_due_date" json:"original_due_date"`
	StartDate               *time.Time                `db:"start_date" json:"start_date,omitempty"`
	State                   valueobject.ScheduleState `db:"state" json:"state"`
	ExpectedPrincipalAmt    string                    `db:"expected_principal_amount" json:"expected_principal_amount"`
	ExpectedInterestAmt     string                    `db:"expected_interest_amount" json:"expected_interest_amount"`
	ExpectedFeeAmt          string                    `db:"expected_fee_amount" json:"expected_fee_amount"`
	ExpectedPenaltyAmt      string                    `db:"expected_penalty_amount" json:"expected_penalty_amount"`
	DuePrincipalAmt         string                    `db:"due_principal_amount" json:"due_principal_amount"`
	DueInterestAmt          string                    `db:"due_interest_amount" json:"due_interest_amount"`
	DueFeeAmt               string                    `db:"due_fee_amount" json:"due_fee_amount"`
	DuePenaltyAmt           string                    `db:"due_penalty_amount" json:"due_penalty_amount"`
	PaidPrincipalAmt        string                    `db:"paid_principal_amount" json:"paid_principal_amount"`
	PaidInterestAmt         string                    `db:"paid_interest_amount" json:"paid_interest_amount"`
	PaidFeeAmt              string                    `db:"paid_fee_amount" json:"paid_fee_amount"`
	PaidPenaltyAmt          string                    `db:"paid_penalty_amount" json:"paid_penalty_amount"`
	DaysPastDue             int                       `db:"days_past_due" json:"days_past_due"`
	LastPenaltyAppliedDate  *time.Time                `db:"last_penalty_applied_date" json:"last_penalty_applied_date,omitempty"`
	LastInterestAppliedDate *time.Time                `db:"last_interest_applied_date" json:"last_interest_applied_date,omitempty"`
	RepaidDate              *time.Time                `db:"repaid_date" json:"repaid_date,omitempty"`
	CreatedAt               time.Time                 `db:"created_at" json:"created_at"`
	UpdatedAt               time.Time                 `db:"updated_at" json:"updated_at"`
}

func (InstallmentSchedule) TableName() string {
	return "installment_schedules"
}

// RecordAllocation applies allocated amounts to this schedule
func (s *InstallmentSchedule) RecordAllocation(principal, interest, fee, penalty float64) {
	if penalty > 0 {
		paid, _ := strconv.ParseFloat(s.PaidPenaltyAmt, 64)
		s.PaidPenaltyAmt = strconv.FormatFloat(paid+penalty, 'f', 4, 64)
		due, _ := strconv.ParseFloat(s.DuePenaltyAmt, 64)
		s.DuePenaltyAmt = strconv.FormatFloat(due-penalty, 'f', 4, 64)
	}
	if fee > 0 {
		paid, _ := strconv.ParseFloat(s.PaidFeeAmt, 64)
		s.PaidFeeAmt = strconv.FormatFloat(paid+fee, 'f', 4, 64)
		due, _ := strconv.ParseFloat(s.DueFeeAmt, 64)
		s.DueFeeAmt = strconv.FormatFloat(due-fee, 'f', 4, 64)
	}
	if interest > 0 {
		paid, _ := strconv.ParseFloat(s.PaidInterestAmt, 64)
		s.PaidInterestAmt = strconv.FormatFloat(paid+interest, 'f', 4, 64)
		due, _ := strconv.ParseFloat(s.DueInterestAmt, 64)
		s.DueInterestAmt = strconv.FormatFloat(due-interest, 'f', 4, 64)
	}
	if principal > 0 {
		paid, _ := strconv.ParseFloat(s.PaidPrincipalAmt, 64)
		s.PaidPrincipalAmt = strconv.FormatFloat(paid+principal, 'f', 4, 64)
		due, _ := strconv.ParseFloat(s.DuePrincipalAmt, 64)
		s.DuePrincipalAmt = strconv.FormatFloat(due-principal, 'f', 4, 64)
	}

	if s.IsFullyPaid() {
		s.State = valueobject.ScheduleStatePaid
		now := time.Now()
		s.RepaidDate = &now
	}

	s.UpdatedAt = time.Now()
}

// UnwindAllocation removes allocated amounts from this schedule
func (s *InstallmentSchedule) UnwindAllocation(principal, interest, fee, penalty float64) {
	if penalty > 0 {
		paid, _ := strconv.ParseFloat(s.PaidPenaltyAmt, 64)
		s.PaidPenaltyAmt = strconv.FormatFloat(paid-penalty, 'f', 4, 64)
		due, _ := strconv.ParseFloat(s.DuePenaltyAmt, 64)
		s.DuePenaltyAmt = strconv.FormatFloat(due+penalty, 'f', 4, 64)
	}
	if fee > 0 {
		paid, _ := strconv.ParseFloat(s.PaidFeeAmt, 64)
		s.PaidFeeAmt = strconv.FormatFloat(paid-fee, 'f', 4, 64)
		due, _ := strconv.ParseFloat(s.DueFeeAmt, 64)
		s.DueFeeAmt = strconv.FormatFloat(due+fee, 'f', 4, 64)
	}
	if interest > 0 {
		paid, _ := strconv.ParseFloat(s.PaidInterestAmt, 64)
		s.PaidInterestAmt = strconv.FormatFloat(paid-interest, 'f', 4, 64)
		due, _ := strconv.ParseFloat(s.DueInterestAmt, 64)
		s.DueInterestAmt = strconv.FormatFloat(due+interest, 'f', 4, 64)
	}
	if principal > 0 {
		paid, _ := strconv.ParseFloat(s.PaidPrincipalAmt, 64)
		s.PaidPrincipalAmt = strconv.FormatFloat(paid-principal, 'f', 4, 64)
		due, _ := strconv.ParseFloat(s.DuePrincipalAmt, 64)
		s.DuePrincipalAmt = strconv.FormatFloat(due+principal, 'f', 4, 64)
	}

	if !s.IsFullyPaid() {
		// Restore the correct state based on whether the due date has already passed.
		// Without this, reversing a payment on a LATE schedule would incorrectly show
		// it as PENDING until the next EOD run.
		now := time.Now()
		dueDay := time.Date(s.DueDate.Year(), s.DueDate.Month(), s.DueDate.Day(), 0, 0, 0, 0, s.DueDate.Location())
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		if today.After(dueDay) {
			s.State = valueobject.ScheduleStateLate
		} else {
			s.State = valueobject.ScheduleStatePending
		}
		s.RepaidDate = nil
	}

	s.UpdatedAt = time.Now()
}

// IsFullyPaid checks if there are any outstanding amounts
func (s *InstallmentSchedule) IsFullyPaid() bool {
	duePrincipal, _ := strconv.ParseFloat(s.DuePrincipalAmt, 64)
	dueInterest, _ := strconv.ParseFloat(s.DueInterestAmt, 64)
	dueFee, _ := strconv.ParseFloat(s.DueFeeAmt, 64)
	duePenalty, _ := strconv.ParseFloat(s.DuePenaltyAmt, 64)
	total := duePrincipal + dueInterest + dueFee + duePenalty
	return total <= 0.0001 // tolerance for floating point
}

// CalculateDue checks if the schedule is past due and updates the state and DaysPastDue
func (s *InstallmentSchedule) CalculateDue(now time.Time) {
	if s.IsFullyPaid() {
		return
	}

	// Snap to start of day for comparison
	currentDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	dueDay := time.Date(s.DueDate.Year(), s.DueDate.Month(), s.DueDate.Day(), 0, 0, 0, 0, s.DueDate.Location())

	if currentDay.After(dueDay) {
		duration := currentDay.Sub(dueDay)
		s.DaysPastDue = int(duration.Hours() / 24)
		if s.DaysPastDue > 0 {
			s.State = valueobject.ScheduleStateLate
		}
	} else {
		s.DaysPastDue = 0
	}
	s.UpdatedAt = now
}

// AccruePenalty calculates and adds a penalty amount to the schedule, returning the accrued amount
func (s *InstallmentSchedule) AccruePenalty(penaltyRate float64, now time.Time) float64 {
	if s.State != valueobject.ScheduleStateLate || s.DaysPastDue <= 0 {
		return 0
	}

	// Ensure we only accrue once per day
	if s.LastPenaltyAppliedDate != nil {
		lastAppliedDay := time.Date(s.LastPenaltyAppliedDate.Year(), s.LastPenaltyAppliedDate.Month(), s.LastPenaltyAppliedDate.Day(), 0, 0, 0, 0, s.LastPenaltyAppliedDate.Location())
		currentDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		if !currentDay.After(lastAppliedDay) {
			return 0 // Already applied today
		}
	}

	duePrincipal, _ := strconv.ParseFloat(s.DuePrincipalAmt, 64)
	if duePrincipal <= 0 {
		return 0
	}

	// Simple penalty: daily rate * due principal
	penaltyAmt := duePrincipal * penaltyRate
	if penaltyAmt > 0 {
		currentDuePenalty, _ := strconv.ParseFloat(s.DuePenaltyAmt, 64)
		s.DuePenaltyAmt = strconv.FormatFloat(currentDuePenalty+penaltyAmt, 'f', 4, 64)

		// Update LastPenaltyAppliedDate
		s.LastPenaltyAppliedDate = &now
		s.UpdatedAt = now
	}

	return penaltyAmt
}

// AccruePenaltyCapped calculates and adds a penalty amount to the schedule up to a maximum allowed headroom limit.
func (s *InstallmentSchedule) AccruePenaltyCapped(penaltyRate float64, now time.Time, maxAllowed float64) float64 {
	if s.State != valueobject.ScheduleStateLate || s.DaysPastDue <= 0 || maxAllowed <= 0 {
		return 0
	}

	// Ensure we only accrue once per day
	if s.LastPenaltyAppliedDate != nil {
		lastAppliedDay := time.Date(s.LastPenaltyAppliedDate.Year(), s.LastPenaltyAppliedDate.Month(), s.LastPenaltyAppliedDate.Day(), 0, 0, 0, 0, s.LastPenaltyAppliedDate.Location())
		currentDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		if !currentDay.After(lastAppliedDay) {
			return 0 // Already applied today
		}
	}

	duePrincipal, _ := strconv.ParseFloat(s.DuePrincipalAmt, 64)
	if duePrincipal <= 0 {
		return 0
	}

	penaltyAmt := duePrincipal * penaltyRate
	if penaltyAmt > maxAllowed {
		penaltyAmt = maxAllowed
	}

	if penaltyAmt > 0 {
		currentDuePenalty, _ := strconv.ParseFloat(s.DuePenaltyAmt, 64)
		s.DuePenaltyAmt = strconv.FormatFloat(currentDuePenalty+penaltyAmt, 'f', 4, 64)
		s.LastPenaltyAppliedDate = &now
		s.UpdatedAt = now
	}

	return penaltyAmt
}
