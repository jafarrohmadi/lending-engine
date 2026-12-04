package service

import (
	"math"
	"strconv"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
)

// DailyInterestResult is the output of a daily interest accrual computation.
type DailyInterestResult struct {
	// Amount is the total interest accrued for the elapsed period.
	// It is 0 when fewer than 1 full day has elapsed since the last accrual.
	Amount float64
	// DaysPassed is the whole number of days elapsed since the last accrual date.
	DaysPassed float64
}

// ComputeDailyInterest calculates accrued interest for a declining-balance loan
// for the number of whole days elapsed since lastApplied.
//
// Rules:
//   - Returns zero Amount when fewer than 1 full day has passed.
//   - Both dates are snapped to midnight before comparison.
//   - daysInYear should come from resolveDaysInYear; pass 365 as a safe default.
//
// The function is pure — it does not read or write any aggregate state.
func ComputeDailyInterest(
	principal float64,
	annualRate float64,
	daysInYear float64,
	lastApplied time.Time,
	now time.Time,
) DailyInterestResult {
	nowStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	lastStart := time.Date(lastApplied.Year(), lastApplied.Month(), lastApplied.Day(), 0, 0, 0, 0, lastApplied.Location())

	daysPassed := nowStart.Sub(lastStart).Hours() / 24.0
	if daysPassed < 1.0 {
		return DailyInterestResult{}
	}

	dailyRate := annualRate / daysInYear
	amount := principal * dailyRate * daysPassed

	return DailyInterestResult{Amount: amount, DaysPassed: daysPassed}
}

// ComputePenaltyForPrincipal computes the penalty accrual for a single
// overdue principal balance, clamped to the remaining cap headroom.
//
//   - capHeadroom should be math.MaxFloat64 (or any large number) when no cap applies.
//   - Returns 0 if the result would be negative after clamping.
//
// The function is pure — it does not read or write any aggregate state.
func ComputePenaltyForPrincipal(duePrincipal, penaltyRate, capHeadroom float64) float64 {
	if duePrincipal <= 0 || penaltyRate <= 0 {
		return 0
	}
	amt := duePrincipal * penaltyRate
	if amt > capHeadroom {
		amt = capHeadroom
	}
	if amt < 0 {
		return 0
	}
	return amt
}

// EarnedScheduleInterest is the part of an installment's projected interest that has been earned
// by now. The interest of the period from StartDate to DueDate is earned evenly per day: nothing
// before the period starts, all of it from the due day on. Without a StartDate the whole amount
// is earned on the due day. Dates are compared as calendar days.
//
// The schedule's interest is what the borrower owes (F-17); this is only how much of it has been
// earned, used to recognise income in the ledger and to price early settlement (F-16).
func EarnedScheduleInterest(s entity.InstallmentSchedule, now time.Time) float64 {
	interest, _ := strconv.ParseFloat(s.ExpectedInterestAmt, 64)
	if interest <= 0 {
		return 0
	}
	day := func(t time.Time) time.Time {
		t = t.In(s.DueDate.Location())
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	}
	today, end := day(now), day(s.DueDate)
	if !today.Before(end) {
		return interest
	}
	if s.StartDate == nil {
		return 0
	}
	start := day(*s.StartDate)
	if !today.After(start) {
		return 0
	}
	// Rounded so a daylight-saving day of 23 or 25 hours still counts as one day.
	periodDays := math.Round(end.Sub(start).Hours() / 24)
	if periodDays <= 0 {
		return interest
	}
	elapsed := math.Round(today.Sub(start).Hours() / 24)
	return interest * elapsed / periodDays
}
