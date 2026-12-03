package service

import "time"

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
