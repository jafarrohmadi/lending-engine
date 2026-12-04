package service

import (
	"fmt"
	"math"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
)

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
		pr := floatPeriodRate(rate, periodUnit, daysInYear)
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
		pr := floatPeriodRate(rate, periodUnit, daysInYear)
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
		pr := floatPeriodRate(rate, periodUnit, daysInYear)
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

// floatPeriodRate converts an annual rate to a per-period rate for the DBR solvers below. They are
// what-if math for the public calculators, not stored money, and stay in float64 (see the guard
// allowlist).
func floatPeriodRate(annualRate float64, periodUnit string, daysInYear float64) float64 {
	switch periodUnit {
	case string(valueobject.PeriodWeek), string(valueobject.PeriodWeeks):
		return annualRate / 52.0
	case string(valueobject.PeriodDay), string(valueobject.PeriodDays):
		return annualRate / daysInYear
	default:
		return annualRate / 12.0
	}
}
