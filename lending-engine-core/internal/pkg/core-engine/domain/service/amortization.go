package service

import (
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/analysis"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/pkg/util/decimal"
	"github.com/oklog/ulid/v2"
)

const decimalZero = "0.0000"

// ScheduleParams holds all configuration needed to project a repayment schedule.
// It is a pure-data struct — no methods, no DB, no account state.
type ScheduleParams struct {
	// Identity
	CompanyID string
	AccountID string

	// Loan parameters
	Principal          decimal.Money
	InterestRate       decimal.Money // annual rate as a fraction, e.g. 0.12 for 12%
	InterestType       string        // "FLAT" or "DECLINING_BALANCE"
	Installments       int
	PeriodUnit         string // "DAYS", "WEEKS", "MONTHS"
	DaysInYear         string // "360", "365", or "ACTUAL"
	RepaymentStructure string // "STATEMENT_BASED" skips generation

	// Timing
	StartDate time.Time

	// Tiered Rate Schedule
	RateSchedule []analysis.RateScheduleItem
}

// GenerateSchedules is a pure domain function that projects an installment repayment schedule.
//
// All amounts are exact decimals rounded half-up to 4 places. The principal parts always sum
// exactly to the principal (the last installment takes the rounding remainder), and for FLAT
// loans the interest parts sum exactly to the total interest.
//
// It returns nil for STATEMENT_BASED accounts (revolving credit), which bill per statement.
func GenerateSchedules(p ScheduleParams) []entity.InstallmentSchedule {
	if p.RepaymentStructure == string(valueobject.RepaymentStructureStatement) {
		return nil
	}

	installments := p.Installments
	if installments <= 0 {
		installments = 1
	}

	daysInYear := DaysInYear(p.DaysInYear, p.StartDate)
	principal := decimal.Round4(p.Principal)

	var principalAmts, interestAmts []decimal.Money
	if len(p.RateSchedule) > 0 {
		principalAmts, interestAmts = decliningBalanceTieredAmortization(principal, installments, p.PeriodUnit, daysInYear, p.RateSchedule)
	} else {
		switch p.InterestType {
		case string(valueobject.InterestTypeFlat):
			principalAmts, interestAmts = flatAmortization(principal, p.InterestRate, installments, p.PeriodUnit, daysInYear)
		default: // "DECLINING_BALANCE" and anything else
			principalAmts, interestAmts = decliningBalanceAmortization(principal, p.InterestRate, installments, p.PeriodUnit, daysInYear)
		}
	}

	return buildScheduleSlice(p.CompanyID, p.AccountID, principalAmts, interestAmts, p.PeriodUnit, p.StartDate, installments)
}

// DaysInYear converts the DaysInYear config to a day count: 360, 365, or the actual length of the
// reference year for ACTUAL.
func DaysInYear(cfg string, ref time.Time) decimal.Money {
	switch cfg {
	case string(valueobject.DaysInYear360):
		return decimal.FromInt(360)
	case string(valueobject.DaysInYearActual):
		return decimal.FromInt(int64(time.Date(ref.Year(), 12, 31, 0, 0, 0, 0, time.UTC).YearDay()))
	default:
		return decimal.FromInt(365)
	}
}

// PeriodRate converts the annual interest rate to a per-period rate (monthly by default).
func PeriodRate(annualRate decimal.Money, periodUnit string, daysInYear decimal.Money) decimal.Money {
	switch periodUnit {
	case string(valueobject.PeriodWeek), string(valueobject.PeriodWeeks):
		return decimal.Div(annualRate, decimal.FromInt(52))
	case string(valueobject.PeriodDay), string(valueobject.PeriodDays):
		return decimal.Div(annualRate, daysInYear)
	default:
		return decimal.Div(annualRate, decimal.FromInt(12))
	}
}

// flatAmortization: equal principal parts and equal interest parts. Total interest is
// principal x rate x tenor_days / days_in_year with 30-day months and 7-day weeks.
func flatAmortization(principal, rate decimal.Money, installments int, periodUnit string, daysInYear decimal.Money) ([]decimal.Money, []decimal.Money) {
	tenorDays := decimal.FromInt(int64(installments))
	switch periodUnit {
	case string(valueobject.PeriodMonth), string(valueobject.PeriodMonths):
		tenorDays = tenorDays.Mul(decimal.FromInt(30))
	case string(valueobject.PeriodWeek), string(valueobject.PeriodWeeks):
		tenorDays = tenorDays.Mul(decimal.FromInt(7))
	case string(valueobject.PeriodYear), string(valueobject.PeriodYears):
		tenorDays = tenorDays.Mul(daysInYear)
	}
	totalInterest := decimal.Round4(decimal.Div(principal.Mul(rate).Mul(tenorDays), daysInYear))
	return decimal.SplitEvenly(principal, installments), decimal.SplitEvenly(totalInterest, installments)
}

// Annuity returns the level payment that repays principal over n periods at rate r per period,
// unrounded: principal x r / (1 - (1 + r)^-n), or principal / n when r is 0.
func Annuity(principal, r decimal.Money, n int) decimal.Money {
	if n <= 0 {
		return principal
	}
	if !r.IsPositive() {
		return decimal.Div(principal, decimal.FromInt(int64(n)))
	}
	growth, err := decimal.FromInt(1).Add(r).PowWithPrecision(decimal.FromInt(int64(n)), decimal.DivisionPrecision)
	if err != nil || growth.IsZero() {
		return decimal.Div(principal, decimal.FromInt(int64(n)))
	}
	factor := decimal.FromInt(1).Sub(decimal.Div(decimal.FromInt(1), growth))
	return decimal.Div(principal.Mul(r), factor)
}

// decliningBalanceAmortization: level installments (annuity). Each period's interest is the
// outstanding balance x period rate, rounded half-up; principal is the rounded payment minus that
// interest; the last installment repays whatever principal is left, so the parts sum exactly.
func decliningBalanceAmortization(principal, annualRate decimal.Money, installments int, periodUnit string, daysInYear decimal.Money) ([]decimal.Money, []decimal.Money) {
	pr := PeriodRate(annualRate, periodUnit, daysInYear)
	pmt := decimal.Round4(Annuity(principal, pr, installments))
	return amortize(principal, installments, func(int) (decimal.Money, decimal.Money) { return pr, pmt })
}

// amortize runs the declining-balance table. tier returns the period rate and rounded payment for
// installment i (1-based).
func amortize(principal decimal.Money, installments int, tier func(i int) (rate, payment decimal.Money)) ([]decimal.Money, []decimal.Money) {
	principals := make([]decimal.Money, installments)
	interests := make([]decimal.Money, installments)
	outstanding := principal
	for i := 1; i <= installments; i++ {
		pr, pmt := tier(i)
		interest := decimal.Round4(outstanding.Mul(pr))
		part := decimal.Min(decimal.NonNegative(pmt.Sub(interest)), outstanding)
		if i == installments {
			part = outstanding
		}
		principals[i-1] = part
		interests[i-1] = interest
		outstanding = outstanding.Sub(part)
	}
	return principals, interests
}

// decliningBalanceTieredAmortization: like decliningBalanceAmortization, but the rate changes per
// tier; at the start of each tier the payment is recomputed over the remaining installments.
func decliningBalanceTieredAmortization(principal decimal.Money, installments int, periodUnit string, daysInYear decimal.Money, schedule []analysis.RateScheduleItem) ([]decimal.Money, []decimal.Money) {
	tierOf := make([]int, installments+1)
	idx, limit := 0, 0
	if len(schedule) > 0 && schedule[0].DurationMonths != nil {
		limit = *schedule[0].DurationMonths
	}
	for i := 1; i <= installments; i++ {
		for idx < len(schedule)-1 && schedule[idx].DurationMonths != nil && i > limit {
			idx++
			if schedule[idx].DurationMonths != nil {
				limit += *schedule[idx].DurationMonths
			}
		}
		tierOf[i] = idx
	}

	var rate, pmt decimal.Money
	outstandingAt := principal
	currentTier := -1
	principals := make([]decimal.Money, installments)
	interests := make([]decimal.Money, installments)
	for i := 1; i <= installments; i++ {
		if tierOf[i] != currentTier {
			currentTier = tierOf[i]
			rate = PeriodRate(decimal.ParseOrZero(schedule[currentTier].Rate), periodUnit, daysInYear)
			pmt = decimal.Round4(Annuity(outstandingAt, rate, installments-i+1))
		}
		interest := decimal.Round4(outstandingAt.Mul(rate))
		part := decimal.Min(decimal.NonNegative(pmt.Sub(interest)), outstandingAt)
		if i == installments {
			part = outstandingAt
		}
		principals[i-1] = part
		interests[i-1] = interest
		outstandingAt = outstandingAt.Sub(part)
	}
	return principals, interests
}

// BuildSchedules turns projected principal and interest parts into installment schedules with
// anchored due dates and per-period start dates. Restructuring uses it for its own amortization.
func BuildSchedules(companyID, accountID string, principals, interests []decimal.Money, periodUnit string, startDate time.Time) []entity.InstallmentSchedule {
	return buildScheduleSlice(companyID, accountID, principals, interests, periodUnit, startDate, len(principals))
}

// buildScheduleSlice assembles the entity.InstallmentSchedule entities from projected amounts.
func buildScheduleSlice(
	companyID, accountID string,
	principals, interests []decimal.Money,
	periodUnit string,
	startDate time.Time,
	installments int,
) []entity.InstallmentSchedule {
	schedules := make([]entity.InstallmentSchedule, 0, installments)
	origStart := startDate
	// origDay anchors the disbursement day-of-month so that every due date is computed from the
	// same origin and never drifts after a short month (31 Aug -> 28 Feb -> 31 Mar).
	origDay := origStart.Day()

	for i := 1; i <= installments; i++ {
		dueDate := advancePeriodAnchored(origStart, origDay, i, periodUnit)
		dueDate = time.Date(dueDate.Year(), dueDate.Month(), dueDate.Day(), 23, 59, 59, 0, dueDate.Location())

		// The period of installment 1 starts at disbursement, later ones at the previous due day.
		periodStart := origStart
		if i > 1 {
			periodStart = advancePeriodAnchored(origStart, origDay, i-1, periodUnit)
		}
		schedStart := time.Date(periodStart.Year(), periodStart.Month(), periodStart.Day(), 0, 0, 0, 0, origStart.Location())

		prinStr := decimal.Format(principals[i-1])
		intStr := decimal.Format(interests[i-1])

		schedules = append(schedules, entity.InstallmentSchedule{
			ID:                   ulid.Make().String(),
			CompanyID:            companyID,
			AccountID:            accountID,
			InstallmentNumber:    i,
			DueDate:              dueDate,
			OriginalDueDate:      dueDate,
			StartDate:            &schedStart,
			State:                valueobject.ScheduleStatePending,
			ExpectedPrincipalAmt: prinStr,
			ExpectedInterestAmt:  intStr,
			ExpectedFeeAmt:       decimalZero,
			ExpectedPenaltyAmt:   decimalZero,
			DuePrincipalAmt:      prinStr,
			DueInterestAmt:       intStr,
			DueFeeAmt:            decimalZero,
			DuePenaltyAmt:        decimalZero,
			PaidPrincipalAmt:     decimalZero,
			PaidInterestAmt:      decimalZero,
			PaidFeeAmt:           decimalZero,
			PaidPenaltyAmt:       decimalZero,
			CreatedAt:            time.Now(),
			UpdatedAt:            time.Now(),
		})
	}
	return schedules
}
