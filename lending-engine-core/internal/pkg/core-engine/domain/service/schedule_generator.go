package service

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/analysis"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/oklog/ulid/v2"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
)

const decimalZero = "0.0000"

// ScheduleParams holds all configuration needed to project a repayment schedule.
// It is a pure-data struct — no methods, no DB, no account state.
type ScheduleParams struct {
	// Identity
	CompanyID string
	AccountID string

	// Loan parameters
	Principal          float64
	InterestRate       float64 // annual rate, e.g. 0.12 for 12%
	InterestType       string  // "FLAT" or "DECLINING_BALANCE"
	Installments       int
	PeriodUnit         string // "DAY", "WEEK", "MONTH", "YEAR"
	DaysInYear         string // "360", "365", or "ACTUAL"
	RepaymentStructure string // "STATEMENT_BASED" skips generation

	// Timing
	StartDate time.Time

	// Tiered Rate Schedule
	RateSchedule []analysis.RateScheduleItem
}

// GenerateSchedules is a pure domain function that projects an installment
// repayment schedule from the given parameters.
//
// It returns an empty slice for STATEMENT_BASED accounts (revolving credit)
// because those generate statements per billing cycle instead.
//
// The function itself has no side effects and does not touch any database.
func GenerateSchedules(p ScheduleParams) []entity.InstallmentSchedule {
	if p.RepaymentStructure == string(valueobject.RepaymentStructureStatement) {
		return nil
	}

	installments := p.Installments
	if installments <= 0 {
		installments = 1
	}

	daysInYear := ResolveDaysInYear(p.DaysInYear, p.StartDate)

	var principalAmts, interestAmts []float64

	if len(p.RateSchedule) > 0 {
		principalAmts, interestAmts = decliningBalanceTieredAmortization(p.Principal, installments, p.PeriodUnit, daysInYear, p.RateSchedule)
	} else {
		switch p.InterestType {
		case string(valueobject.InterestTypeFlat):
			principalAmts, interestAmts = flatAmortization(p.Principal, p.InterestRate, float64(installments), p.PeriodUnit, daysInYear)
		default: // "DECLINING_BALANCE" and anything else
			principalAmts, interestAmts = decliningBalanceAmortization(p.Principal, p.InterestRate, installments, p.PeriodUnit, daysInYear)
		}
	}

	return buildScheduleSlice(p.CompanyID, p.AccountID, principalAmts, interestAmts, p.PeriodUnit, p.StartDate, installments)
}

// ResolveDaysInYear converts the DaysInYear config string to a float.
func ResolveDaysInYear(cfg string, ref time.Time) float64 {
	switch cfg {
	case string(valueobject.DaysInYear360):
		return 360.0
	case string(valueobject.DaysInYearActual):
		return float64(time.Date(ref.Year(), 12, 31, 0, 0, 0, 0, time.UTC).YearDay())
	default:
		return 365.0
	}
}

// periodRate converts the annual interest rate to a per-period rate.
func periodRate(annualRate float64, periodUnit string, daysInYear float64) float64 {
	switch periodUnit {
	case string(valueobject.PeriodMonth), string(valueobject.PeriodMonths):
		return annualRate / 12.0
	case string(valueobject.PeriodWeek), string(valueobject.PeriodWeeks):
		return annualRate / 52.0
	case string(valueobject.PeriodDay), string(valueobject.PeriodDays):
		return annualRate / daysInYear
	default:
		return annualRate / 12.0 // default monthly
	}
}

// flatAmortization computes equal principal + flat interest installments.
func flatAmortization(principal, rate, installments float64, periodUnit string, daysInYear float64) ([]float64, []float64) {
	tenorDays := installments
	switch periodUnit {
	case string(valueobject.PeriodMonth), string(valueobject.PeriodMonths):
		tenorDays *= 30.0
	case string(valueobject.PeriodWeek), string(valueobject.PeriodWeeks):
		tenorDays *= 7.0
	case string(valueobject.PeriodYear), string(valueobject.PeriodYears):
		tenorDays *= daysInYear
	}

	totalInterest := principal * rate * (tenorDays / daysInYear)
	perInstallment := int(installments)

	installmentPrincipal := principal / float64(perInstallment)
	installmentInterest := totalInterest / float64(perInstallment)

	principals := make([]float64, perInstallment)
	interests := make([]float64, perInstallment)
	for i := range principals {
		principals[i] = installmentPrincipal
		interests[i] = installmentInterest
	}
	return principals, interests
}

// decliningBalanceAmortization computes annuity (PMT) installments.
func decliningBalanceAmortization(principal, annualRate float64, installments int, periodUnit string, daysInYear float64) ([]float64, []float64) {
	pr := periodRate(annualRate, periodUnit, daysInYear)

	pmt := 0.0
	if pr > 0 {
		pmt = (principal * pr) / (1 - math.Pow(1+pr, -float64(installments)))
	} else {
		pmt = principal / float64(installments)
	}

	principals := make([]float64, installments)
	interests := make([]float64, installments)
	outstanding := principal

	for i := 0; i < installments; i++ {
		interestForPeriod := outstanding * pr
		principalForPeriod := pmt - interestForPeriod

		// Last installment absorbs rounding residual
		if i == installments-1 {
			principalForPeriod = outstanding
		}

		principals[i] = principalForPeriod
		interests[i] = interestForPeriod
		outstanding -= principalForPeriod
	}
	return principals, interests
}

// buildScheduleSlice assembles the entity.InstallmentSchedule entities from projected amounts.
func buildScheduleSlice(
	companyID, accountID string,
	principals, interests []float64,
	periodUnit string,
	startDate time.Time,
	installments int,
) []entity.InstallmentSchedule {
	schedules := make([]entity.InstallmentSchedule, 0, installments)
	origStart := startDate
	// origDay anchors the disbursement day-of-month so that advancePeriod always
	// adds i months from the SAME origin, preventing drift after short months
	// (e.g. a disbursement on 31 Aug would previously land on 28 Feb and then
	// shift to 28 Mar instead of 31 Mar for the next instalment).
	origDay := origStart.Day()

	for i := 1; i <= installments; i++ {
		// Always compute due date from origStart (with the stable origDay anchor)
		// rather than from the previous dueDate, which may have been clamped to
		// a shorter month.
		dueDate := advancePeriodAnchored(origStart, origDay, i, periodUnit)
		dueDate = time.Date(dueDate.Year(), dueDate.Month(), dueDate.Day(), 23, 59, 59, 0, dueDate.Location())

		// schedStart is the start of the period window for this instalment:
		// instalment 1 starts from origStart, subsequent ones from previous due day.
		var periodStart time.Time
		if i == 1 {
			periodStart = origStart
		} else {
			prev := advancePeriodAnchored(origStart, origDay, i-1, periodUnit)
			periodStart = prev
		}
		schedStart := time.Date(periodStart.Year(), periodStart.Month(), periodStart.Day(), 0, 0, 0, 0, origStart.Location())

		prinStr := strconv.FormatFloat(principals[i-1], 'f', 4, 64)
		intStr := strconv.FormatFloat(interests[i-1], 'f', 4, 64)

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

// advancePeriodAnchored adds i periods from origin, but always uses anchorDay as the
// target day-of-month so the date never drifts after a short month (e.g. February).
// For non-monthly units it delegates to advancePeriod unchanged.
func advancePeriodAnchored(origin time.Time, anchorDay int, i int, periodUnit string) time.Time {
	switch periodUnit {
	case string(valueobject.PeriodMonth), string(valueobject.PeriodMonths):
		targetYear := origin.Year()
		targetMonth := int(origin.Month()) + i
		for targetMonth > 12 {
			targetMonth -= 12
			targetYear++
		}
		for targetMonth < 1 {
			targetMonth += 12
			targetYear--
		}
		// Use the original disbursement anchorDay, clamped to the target month's last day.
		lastDay := time.Date(targetYear, time.Month(targetMonth+1), 0, 0, 0, 0, 0, origin.Location()).Day()
		day := anchorDay
		if day > lastDay {
			day = lastDay
		}
		return time.Date(targetYear, time.Month(targetMonth), day, origin.Hour(), origin.Minute(), origin.Second(), origin.Nanosecond(), origin.Location())
	default:
		// For WEEK and DAY period units, delegate to existing advancePeriod.
		return advancePeriod(origin, i, periodUnit)
	}
}

// advancePeriod adds i periods of the given unit to the origin date.
func advancePeriod(origin time.Time, i int, periodUnit string) time.Time {
	switch periodUnit {
	case string(valueobject.PeriodMonth), string(valueobject.PeriodMonths):
		targetYear := origin.Year()
		targetMonth := int(origin.Month()) + i
		for targetMonth > 12 {
			targetMonth -= 12
			targetYear++
		}
		for targetMonth < 1 {
			targetMonth += 12
			targetYear--
		}
		lastDay := time.Date(targetYear, time.Month(targetMonth+1), 0, 0, 0, 0, 0, origin.Location()).Day()
		day := origin.Day()
		if day > lastDay {
			day = lastDay
		}
		return time.Date(targetYear, time.Month(targetMonth), day, origin.Hour(), origin.Minute(), origin.Second(), origin.Nanosecond(), origin.Location())
	case string(valueobject.PeriodWeek), string(valueobject.PeriodWeeks):
		return origin.AddDate(0, 0, 7*i)
	case string(valueobject.PeriodDay), string(valueobject.PeriodDays):
		return origin.AddDate(0, 0, i)
	default:
		// Default to monthly EOM behavior
		targetYear := origin.Year()
		targetMonth := int(origin.Month()) + i
		for targetMonth > 12 {
			targetMonth -= 12
			targetYear++
		}
		for targetMonth < 1 {
			targetMonth += 12
			targetYear--
		}
		lastDay := time.Date(targetYear, time.Month(targetMonth+1), 0, 0, 0, 0, 0, origin.Location()).Day()
		day := origin.Day()
		if day > lastDay {
			day = lastDay
		}
		return time.Date(targetYear, time.Month(targetMonth), day, origin.Hour(), origin.Minute(), origin.Second(), origin.Nanosecond(), origin.Location())
	}
}

// SolveMaxPrincipal calculates the maximum principal that yields a DBR exactly equal to targetDBRPercent.
// DBR = ((existingDebt + PMT) / monthlyIncome) * 100
// targetPMT = (targetDBRPercent / 100) * monthlyIncome - existingDebt
func SolveMaxPrincipal(monthlyIncome, existingDebt, targetDBRPercent, rate float64, tenor int, interestType string) float64 {
	if monthlyIncome <= 0 {
		return 0.0
	}
	targetPMT := (targetDBRPercent / 100.0) * monthlyIncome - existingDebt
	if targetPMT <= 0 {
		return 0.0
	}

	periodUnit := string(valueobject.PeriodMonth)
	daysInYear := 365.0

	switch interestType {
	case string(valueobject.InterestTypeFlat):
		// PMT = principal * (1.0 / tenor + rate * 30.0 / daysInYear)
		factor := 1.0/float64(tenor) + rate*30.0/daysInYear
		if factor <= 0 {
			return 0.0
		}
		return targetPMT / factor

	default: // "DECLINING_BALANCE"
		pr := periodRate(rate, periodUnit, daysInYear)
		if pr > 0 {
			// PMT = (principal * pr) / (1 - (1 + pr)^(-tenor))
			// principal = targetPMT * (1 - (1 + pr)^(-tenor)) / pr
			return targetPMT * (1.0 - math.Pow(1.0+pr, -float64(tenor))) / pr
		} else {
			// PMT = principal / tenor
			return targetPMT * float64(tenor)
		}
	}
}

// SolveMaxTenor calculates the minimum tenor (months) that yields a DBR <= targetDBRPercent.
// If no tenor up to maxTenorAllowed satisfies the DBR constraint, returns an error.
func SolveMaxTenor(principal, monthlyIncome, existingDebt, targetDBRPercent, rate float64, interestType string, maxTenorAllowed int) (int, error) {
	if monthlyIncome <= 0 {
		return 0, fmt.Errorf("no tenor satisfies target DBR")
	}
	targetPMT := (targetDBRPercent / 100.0) * monthlyIncome - existingDebt
	if targetPMT <= 0 {
		return 0, fmt.Errorf("no tenor satisfies target DBR")
	}

	periodUnit := string(valueobject.PeriodMonth)
	daysInYear := 365.0

	var minTenor int
	switch interestType {
	case string(valueobject.InterestTypeFlat):
		// PMT = principal * (1.0 / tenor + rate * 30.0 / daysInYear) <= targetPMT
		// 1.0 / tenor <= targetPMT / principal - rate * 30.0 / daysInYear
		interestFactor := rate * 30.0 / daysInYear
		diff := targetPMT/principal - interestFactor
		if diff <= 0 {
			return 0, fmt.Errorf("no tenor satisfies target DBR")
		}
		tenorFloat := 1.0 / diff
		minTenor = int(math.Ceil(tenorFloat))

	default: // "DECLINING_BALANCE"
		pr := periodRate(rate, periodUnit, daysInYear)
		if pr > 0 {
			// Interest portion alone must be less than targetPMT
			if principal*pr >= targetPMT {
				return 0, fmt.Errorf("no tenor satisfies target DBR")
			}
			// tenor >= ln(1 / (1 - (principal * pr) / targetPMT)) / ln(1 + pr)
			val := 1.0 - (principal*pr)/targetPMT
			if val <= 0 {
				return 0, fmt.Errorf("no tenor satisfies target DBR")
			}
			tenorFloat := math.Log(1.0/val) / math.Log(1.0+pr)
			minTenor = int(math.Ceil(tenorFloat))
		} else {
			minTenor = int(math.Ceil(principal / targetPMT))
		}
	}

	if minTenor < 1 {
		minTenor = 1
	}

	if minTenor > maxTenorAllowed {
		return 0, fmt.Errorf("no tenor satisfies target DBR")
	}

	return minTenor, nil
}

// SolveMaxRateIncrease calculates the maximum rate increase (in decimal, e.g. 0.032 for 3.2%)
// that is allowed before the DBR reaches targetDBRPercent.
func SolveMaxRateIncrease(principal, monthlyIncome, existingDebt, targetDBRPercent, currentRate float64, tenor int, interestType string) (float64, error) {
	if monthlyIncome <= 0 {
		return 0.0, fmt.Errorf("no rate satisfies target DBR")
	}
	targetPMT := (targetDBRPercent / 100.0) * monthlyIncome - existingDebt
	if targetPMT <= 0 {
		return 0.0, nil
	}

	calculatePMT := func(rate float64) float64 {
		periodUnit := string(valueobject.PeriodMonth)
		daysInYear := 365.0
		if interestType == string(valueobject.InterestTypeFlat) {
			totalInterest := principal * rate * (float64(tenor) * 30.0 / daysInYear)
			return (principal + totalInterest) / float64(tenor)
		}
		pr := periodRate(rate, periodUnit, daysInYear)
		if pr > 0 {
			return (principal * pr) / (1.0 - math.Pow(1.0+pr, -float64(tenor)))
		}
		return principal / float64(tenor)
	}

	// If current rate already exceeds target PMT, no increase is possible
	if calculatePMT(currentRate) >= targetPMT {
		return 0.0, nil
	}

	if interestType == string(valueobject.InterestTypeFlat) {
		daysInYear := 365.0
		val := targetPMT / principal - 1.0/float64(tenor)
		if val <= 0 {
			return 0.0, nil
		}
		targetRate := val * (daysInYear / 30.0)
		increase := targetRate - currentRate
		if increase < 0 {
			return 0.0, nil
		}
		return increase, nil
	}

	// DECLINING_BALANCE:
	// Use binary search to solve for the interest rate that yields targetPMT.
	// Since interest rate cannot be negative, start low at currentRate.
	low := currentRate
	high := 50.0 // 5000% annual rate (extremely high limit to guarantee bounds)

	// Verify if high rate actually exceeds targetPMT
	if calculatePMT(high) < targetPMT {
		return high - currentRate, nil
	}

	for iter := 0; iter < 100; iter++ {
		mid := (low + high) / 2.0
		val := calculatePMT(mid)
		if math.Abs(val-targetPMT) < 1e-9 {
			low = mid
			break
		}
		if val < targetPMT {
			low = mid
		} else {
			high = mid
		}
	}

	increase := low - currentRate
	if increase < 0 {
		return 0.0, nil
	}
	return increase, nil
}


func decliningBalanceTieredAmortization(
	principal float64,
	installments int,
	periodUnit string,
	daysInYear float64,
	schedule []analysis.RateScheduleItem,
) ([]float64, []float64) {
	principals := make([]float64, installments)
	interests := make([]float64, installments)

	outstanding := principal

	currentTierIdx := 0
	tierStartInstallment := 1
	var currentPMT float64
	var currentPeriodRate float64

	for i := 1; i <= installments; i++ {
		isNewTier := false
		if i == 1 {
			isNewTier = true
		} else {
			if currentTierIdx < len(schedule)-1 {
				tierLimit := 0
				for t := 0; t <= currentTierIdx; t++ {
					tierLimit += *schedule[t].DurationMonths
				}
				if i > tierLimit {
					currentTierIdx++
					tierStartInstallment = i
					isNewTier = true
				}
			}
		}

		if isNewTier {
			rateVal, _ := strconv.ParseFloat(schedule[currentTierIdx].Rate, 64)
			currentPeriodRate = periodRate(rateVal, periodUnit, daysInYear)

			tierRemainingInstallments := installments - tierStartInstallment + 1

			if currentPeriodRate > 0 {
				currentPMT = (outstanding * currentPeriodRate) / (1.0 - math.Pow(1.0+currentPeriodRate, -float64(tierRemainingInstallments)))
			} else {
				currentPMT = outstanding / float64(tierRemainingInstallments)
			}
		}

		interestForPeriod := outstanding * currentPeriodRate
		principalForPeriod := currentPMT - interestForPeriod

		if i == installments {
			principalForPeriod = outstanding
			interestForPeriod = outstanding * currentPeriodRate
		}

		principals[i-1] = principalForPeriod
		interests[i-1] = interestForPeriod
		outstanding -= principalForPeriod
	}

	return principals, interests
}

