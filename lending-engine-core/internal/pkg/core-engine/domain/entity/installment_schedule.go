package entity

import (
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/pkg/util/decimal"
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
func (s *InstallmentSchedule) RecordAllocation(principal, interest, fee, penalty decimal.Money) {
	for _, c := range []struct {
		paid, due *string
		amt       decimal.Money
	}{
		{&s.PaidPenaltyAmt, &s.DuePenaltyAmt, penalty},
		{&s.PaidFeeAmt, &s.DueFeeAmt, fee},
		{&s.PaidInterestAmt, &s.DueInterestAmt, interest},
		{&s.PaidPrincipalAmt, &s.DuePrincipalAmt, principal},
	} {
		if c.amt.IsPositive() {
			shift(c.paid, c.amt)
			shift(c.due, c.amt.Neg())
		}
	}

	if s.IsFullyPaid() {
		s.State = valueobject.ScheduleStatePaid
		now := time.Now()
		s.RepaidDate = &now
	}

	s.UpdatedAt = time.Now()
}

// UnwindAllocation removes allocated amounts from this schedule
func (s *InstallmentSchedule) UnwindAllocation(principal, interest, fee, penalty decimal.Money) {
	for _, c := range []struct {
		paid, due *string
		amt       decimal.Money
	}{
		{&s.PaidPenaltyAmt, &s.DuePenaltyAmt, penalty},
		{&s.PaidFeeAmt, &s.DueFeeAmt, fee},
		{&s.PaidInterestAmt, &s.DueInterestAmt, interest},
		{&s.PaidPrincipalAmt, &s.DuePrincipalAmt, principal},
	} {
		if c.amt.IsPositive() {
			shift(c.paid, c.amt.Neg())
			shift(c.due, c.amt)
		}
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
	return dueTotal(s.DuePrincipalAmt, s.DueInterestAmt, s.DueFeeAmt, s.DuePenaltyAmt).LessThanOrEqual(paidTolerance)
}

// CalculateDue checks if the schedule is past due and updates the state and DaysPastDue
func (s *InstallmentSchedule) CalculateDue(now time.Time) {
	if s.IsFullyPaid() || s.State == valueobject.ScheduleStateRestructured {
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

// AccruePenalty adds one day's penalty (due principal x daily rate, rounded half-up) to a LATE
// schedule, at most once per calendar day, and returns it.
func (s *InstallmentSchedule) AccruePenalty(penaltyRate decimal.Money, now time.Time) decimal.Money {
	return s.accruePenalty(penaltyRate, now, nil)
}

// AccruePenaltyCapped is AccruePenalty limited to maxAllowed (the OJK cap headroom).
func (s *InstallmentSchedule) AccruePenaltyCapped(penaltyRate decimal.Money, now time.Time, maxAllowed decimal.Money) decimal.Money {
	if !maxAllowed.IsPositive() {
		return decimal.Zero()
	}
	return s.accruePenalty(penaltyRate, now, &maxAllowed)
}

func (s *InstallmentSchedule) accruePenalty(penaltyRate decimal.Money, now time.Time, maxAllowed *decimal.Money) decimal.Money {
	if s.State != valueobject.ScheduleStateLate || s.DaysPastDue <= 0 {
		return decimal.Zero()
	}

	// Ensure we only accrue once per day
	if s.LastPenaltyAppliedDate != nil {
		lastAppliedDay := time.Date(s.LastPenaltyAppliedDate.Year(), s.LastPenaltyAppliedDate.Month(), s.LastPenaltyAppliedDate.Day(), 0, 0, 0, 0, s.LastPenaltyAppliedDate.Location())
		currentDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		if !currentDay.After(lastAppliedDay) {
			return decimal.Zero() // Already applied today
		}
	}

	duePrincipal := decimal.ParseOrZero(s.DuePrincipalAmt)
	if !duePrincipal.IsPositive() {
		return decimal.Zero()
	}

	penaltyAmt := decimal.Round4(duePrincipal.Mul(penaltyRate))
	if maxAllowed != nil {
		penaltyAmt = decimal.Min(penaltyAmt, *maxAllowed)
	}
	if penaltyAmt.IsPositive() {
		shift(&s.DuePenaltyAmt, penaltyAmt)
		s.LastPenaltyAppliedDate = &now
		s.UpdatedAt = now
		return penaltyAmt
	}
	return decimal.Zero()
}
