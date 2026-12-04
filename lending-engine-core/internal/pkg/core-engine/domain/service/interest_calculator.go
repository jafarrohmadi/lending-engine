package service

import (
	"math"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/pkg/util/decimal"
)

// DailyInterestResult is the output of a daily interest accrual computation.
type DailyInterestResult struct {
	// Amount is the interest for the elapsed days, rounded half-up to 4 decimals. It is 0 when
	// less than one full day has elapsed since the last accrual.
	Amount decimal.Money
	// DaysPassed is the whole number of days elapsed since the last accrual date.
	DaysPassed int64
}

// wholeDays is the number of calendar days from a to b (both snapped to midnight in their own
// zone), rounded so a 23- or 25-hour daylight-saving day still counts as one.
func wholeDays(a, b time.Time) int64 {
	as := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, a.Location())
	bs := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, b.Location())
	return int64(math.Round(bs.Sub(as).Hours() / 24))
}

// ComputeDailyInterest is the interest on principal at annualRate for the whole days elapsed
// since lastApplied: principal x annualRate / daysInYear x days. Used by revolving accounts. The
// function is pure.
func ComputeDailyInterest(principal, annualRate, daysInYear decimal.Money, lastApplied, now time.Time) DailyInterestResult {
	days := wholeDays(lastApplied, now)
	if days < 1 {
		return DailyInterestResult{Amount: decimal.Zero()}
	}
	amount := decimal.Div(principal.Mul(annualRate).Mul(decimal.FromInt(days)), daysInYear)
	return DailyInterestResult{Amount: decimal.Round4(amount), DaysPassed: days}
}

// ComputePenaltyForPrincipal is the daily penalty on an overdue principal, rounded half-up and
// clamped to the remaining cap headroom. Never negative. The function is pure.
func ComputePenaltyForPrincipal(duePrincipal, penaltyRate, capHeadroom decimal.Money) decimal.Money {
	if !duePrincipal.IsPositive() || !penaltyRate.IsPositive() {
		return decimal.Zero()
	}
	return decimal.NonNegative(decimal.Min(decimal.Round4(duePrincipal.Mul(penaltyRate)), capHeadroom))
}

// EarnedScheduleInterest is the part of an installment's projected interest that has been earned
// by now, rounded half-up. The interest of the period from StartDate to DueDate is earned evenly
// per day: nothing before the period starts, all of it from the due day on. Without a StartDate
// the whole amount is earned on the due day. Dates are compared as calendar days.
//
// The schedule's interest is what the borrower owes (F-17); this is only how much of it has been
// earned, used to recognise income in the ledger and to price early settlement (F-16).
func EarnedScheduleInterest(s entity.InstallmentSchedule, now time.Time) decimal.Money {
	interest := decimal.ParseOrZero(s.ExpectedInterestAmt)
	if !interest.IsPositive() {
		return decimal.Zero()
	}
	loc := s.DueDate.Location()
	today := now.In(loc)
	if wholeDays(today, s.DueDate) <= 0 {
		return interest
	}
	if s.StartDate == nil {
		return decimal.Zero()
	}
	start := s.StartDate.In(loc)
	elapsed := wholeDays(start, today)
	if elapsed <= 0 {
		return decimal.Zero()
	}
	period := wholeDays(start, s.DueDate)
	if period <= 0 {
		return interest
	}
	return decimal.Round4(decimal.Div(interest.Mul(decimal.FromInt(elapsed)), decimal.FromInt(period)))
}
