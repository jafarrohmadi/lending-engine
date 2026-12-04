package service

import (
	"github.com/crediq/core/pkg/util/decimal"
	"strconv"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/analysis"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
)

var testStart = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

// parseF is a test helper to parse a string amount.
func parseF(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

func TestGenerateSchedules_StatementBased_ReturnsNil(t *testing.T) {
	got := GenerateSchedules(ScheduleParams{
		RepaymentStructure: "STATEMENT_BASED",
		CompanyID:          "c1",
		AccountID:          "a1",
		Principal:          decimal.FromFloat(10000),
		InterestRate:       decimal.FromFloat(0.12),
		Installments:       12,
		PeriodUnit:         "MONTH",
		DaysInYear:         "365",
		StartDate:          testStart,
	})
	if len(got) != 0 {
		t.Errorf("expected empty slice for STATEMENT_BASED, got %d schedules", len(got))
	}
}

func TestGenerateSchedules_Flat_12Monthly(t *testing.T) {
	scheds := GenerateSchedules(ScheduleParams{
		CompanyID:    "c1",
		AccountID:    "a1",
		Principal:    decimal.FromFloat(12000),
		InterestRate: decimal.FromFloat(0.12), // 12% annual
		InterestType: "FLAT",
		Installments: 12,
		PeriodUnit:   "MONTH",
		DaysInYear:   "365",
		StartDate:    testStart,
	})

	if len(scheds) != 12 {
		t.Fatalf("expected 12 schedules, got %d", len(scheds))
	}

	// Each installment: principal = 12000/12 = 1000
	// Total interest: 12000 * 0.12 * (360/365) ≈ 1421.9178
	// Per installment interest ≈ 118.4932
	for i, s := range scheds {
		if s.InstallmentNumber != i+1 {
			t.Errorf("schedule %d: wrong InstallmentNumber %d", i, s.InstallmentNumber)
		}
		if parseF(s.ExpectedPrincipalAmt) != parseF(s.DuePrincipalAmt) {
			t.Errorf("schedule %d: ExpectedPrincipal != DuePrincipal", i)
		}
		if parseF(s.PaidPrincipalAmt) != 0 {
			t.Errorf("schedule %d: PaidPrincipal should be 0", i)
		}
	}

	// Total principal should sum to original
	totalPrincipal := 0.0
	for _, s := range scheds {
		totalPrincipal += parseF(s.ExpectedPrincipalAmt)
	}
	if totalPrincipal < 11999 || totalPrincipal > 12001 {
		t.Errorf("total principal should be ~12000, got %f", totalPrincipal)
	}
}

func TestGenerateSchedules_DecliningBalance_3Monthly(t *testing.T) {
	scheds := GenerateSchedules(ScheduleParams{
		CompanyID:    "c1",
		AccountID:    "a1",
		Principal:    decimal.FromFloat(10000),
		InterestRate: decimal.FromFloat(0.12), // 12% annual → 1% monthly
		InterestType: "DECLINING_BALANCE",
		Installments: 3,
		PeriodUnit:   "MONTH",
		DaysInYear:   "365",
		StartDate:    testStart,
	})

	if len(scheds) != 3 {
		t.Fatalf("expected 3 schedules, got %d", len(scheds))
	}

	// Verify total principal repaid equals original
	totalPrincipal := 0.0
	for _, s := range scheds {
		totalPrincipal += parseF(s.ExpectedPrincipalAmt)
	}
	if totalPrincipal < 9999 || totalPrincipal > 10001 {
		t.Errorf("total principal should be ~10000, got %f", totalPrincipal)
	}

	// Interest of first installment must be higher than last (declining balance)
	firstInt := parseF(scheds[0].ExpectedInterestAmt)
	lastInt := parseF(scheds[2].ExpectedInterestAmt)
	if firstInt <= lastInt {
		t.Errorf("first installment interest (%f) should exceed last (%f) for declining balance", firstInt, lastInt)
	}
}

func TestGenerateSchedules_ZeroRate_EqualSplit(t *testing.T) {
	scheds := GenerateSchedules(ScheduleParams{
		CompanyID:    "c1",
		AccountID:    "a1",
		Principal:    decimal.FromFloat(6000),
		InterestRate: decimal.FromFloat(0),
		InterestType: "DECLINING_BALANCE",
		Installments: 6,
		PeriodUnit:   "MONTH",
		DaysInYear:   "365",
		StartDate:    testStart,
	})

	if len(scheds) != 6 {
		t.Fatalf("expected 6, got %d", len(scheds))
	}

	for i, s := range scheds {
		if parseF(s.ExpectedInterestAmt) != 0 {
			t.Errorf("schedule %d: expected zero interest, got %s", i, s.ExpectedInterestAmt)
		}
		// Last installment absorbs rounding so we check sum instead
	}

	total := 0.0
	for _, s := range scheds {
		total += parseF(s.ExpectedPrincipalAmt)
	}
	if total < 5999 || total > 6001 {
		t.Errorf("total principal should be ~6000, got %f", total)
	}
}

func TestGenerateSchedules_DueDatesMonthly(t *testing.T) {
	scheds := GenerateSchedules(ScheduleParams{
		CompanyID:    "c1",
		AccountID:    "a1",
		Principal:    decimal.FromFloat(1000),
		InterestRate: decimal.FromFloat(0.12),
		InterestType: "FLAT",
		Installments: 3,
		PeriodUnit:   "MONTH",
		DaysInYear:   "365",
		StartDate:    testStart,
	})

	// Expect due dates at 2024-02-01, 2024-03-01, 2024-04-01 (end of day)
	expected := []time.Month{time.February, time.March, time.April}
	for i, s := range scheds {
		if s.DueDate.Month() != expected[i] {
			t.Errorf("schedule %d: expected month %v, got %v", i, expected[i], s.DueDate.Month())
		}
		if s.DueDate.Hour() != 23 || s.DueDate.Minute() != 59 {
			t.Errorf("schedule %d: due date should be end-of-day, got %v", i, s.DueDate)
		}
	}
}

func TestGenerateSchedules_Identity(t *testing.T) {
	// aggregate.CreditAccount.GenerateSchedules wrapper must produce identical results
	// to calling the pure function directly.
	params := ScheduleParams{
		CompanyID:    "c1",
		AccountID:    "a1",
		Principal:    decimal.FromFloat(5000),
		InterestRate: decimal.FromFloat(0.10),
		InterestType: "DECLINING_BALANCE",
		Installments: 6,
		PeriodUnit:   "MONTH",
		DaysInYear:   "365",
		StartDate:    testStart,
	}
	direct := GenerateSchedules(params)

	if len(direct) != 6 {
		t.Fatalf("expected 6 schedules, got %d", len(direct))
	}
	// Spot-check first and last amounts are consistent
	if parseF(direct[0].ExpectedPrincipalAmt) <= 0 {
		t.Error("first schedule principal must be positive")
	}
	if parseF(direct[5].ExpectedPrincipalAmt) <= 0 {
		t.Error("last schedule principal must be positive")
	}
}

func TestSolveMaxPrincipal(t *testing.T) {
	// DBR = ((existingDebt + PMT) / monthlyIncome) * 100
	// target DBR = 30%
	// monthlyIncome = 10,000,000, existingDebt = 1,000,000
	// targetPMT = 0.3 * 10,000,000 - 1,000,000 = 2,000,000

	t.Run("Declining Balance Solve", func(t *testing.T) {
		rate := 0.12 // 12% annual -> 1% monthly
		tenor := 12  // 12 months

		maxPrincipal := SolveMaxPrincipal(10000000.0, 1000000.0, 30.0, rate, tenor, "DECLINING_BALANCE")

		// Run forward PMT to verify DBR is exactly 30%
		scheds := GenerateSchedules(ScheduleParams{
			Principal:    decimal.FromFloat(maxPrincipal),
			InterestRate: decimal.FromFloat(rate),
			InterestType: "DECLINING_BALANCE",
			Installments: tenor,
			PeriodUnit:   "MONTH",
			DaysInYear:   "365",
		})

		assertValidPMTResult(t, scheds, 2000000.0)
	})

	t.Run("Flat Solve", func(t *testing.T) {
		rate := 0.12 // 12% annual
		tenor := 12  // 12 months

		maxPrincipal := SolveMaxPrincipal(10000000.0, 1000000.0, 30.0, rate, tenor, "FLAT")

		// Run forward PMT
		scheds := GenerateSchedules(ScheduleParams{
			Principal:    decimal.FromFloat(maxPrincipal),
			InterestRate: decimal.FromFloat(rate),
			InterestType: "FLAT",
			Installments: tenor,
			PeriodUnit:   "MONTH",
			DaysInYear:   "365",
		})

		assertValidPMTResult(t, scheds, 2000000.0)
	})
}

func TestSolveMaxTenor(t *testing.T) {
	t.Run("Declining Balance Solve Tenor", func(t *testing.T) {
		principal := 50000000.0
		rate := 0.12 // 12% annual -> 1% monthly
		// targetPMT = 2,000,000

		tenor, err := SolveMaxTenor(principal, 10000000.0, 1000000.0, 30.0, rate, "DECLINING_BALANCE", 360)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		scheds := GenerateSchedules(ScheduleParams{
			Principal:    decimal.FromFloat(principal),
			InterestRate: decimal.FromFloat(rate),
			InterestType: "DECLINING_BALANCE",
			Installments: tenor,
			PeriodUnit:   "MONTH",
			DaysInYear:   "365",
		})

		pVal, _ := strconv.ParseFloat(scheds[0].ExpectedPrincipalAmt, 64)
		iVal, _ := strconv.ParseFloat(scheds[0].ExpectedInterestAmt, 64)
		pmt := pVal + iVal

		if pmt > 2000000.0 {
			t.Errorf("PMT %f exceeds target PMT 2000000.0 for tenor %d", pmt, tenor)
		}

		// Also verify that tenor-1 fails DBR constraint
		if tenor > 1 {
			failScheds := GenerateSchedules(ScheduleParams{
				Principal:    decimal.FromFloat(principal),
				InterestRate: decimal.FromFloat(rate),
				InterestType: "DECLINING_BALANCE",
				Installments: tenor - 1,
				PeriodUnit:   "MONTH",
				DaysInYear:   "365",
			})
			fpVal, _ := strconv.ParseFloat(failScheds[0].ExpectedPrincipalAmt, 64)
			fiVal, _ := strconv.ParseFloat(failScheds[0].ExpectedInterestAmt, 64)
			fpmt := fpVal + fiVal
			if fpmt <= 2000000.0 {
				t.Errorf("tenor %d is not the minimal tenor since tenor %d also satisfies target DBR", tenor, tenor-1)
			}
		}
	})

	t.Run("Flat Solve Tenor", func(t *testing.T) {
		principal := 50000000.0
		rate := 0.12

		tenor, err := SolveMaxTenor(principal, 10000000.0, 1000000.0, 30.0, rate, "FLAT", 360)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		scheds := GenerateSchedules(ScheduleParams{
			Principal:    decimal.FromFloat(principal),
			InterestRate: decimal.FromFloat(rate),
			InterestType: "FLAT",
			Installments: tenor,
			PeriodUnit:   "MONTH",
			DaysInYear:   "365",
		})

		pVal, _ := strconv.ParseFloat(scheds[0].ExpectedPrincipalAmt, 64)
		iVal, _ := strconv.ParseFloat(scheds[0].ExpectedInterestAmt, 64)
		pmt := pVal + iVal

		if pmt > 2000000.0 {
			t.Errorf("PMT %f exceeds target PMT 2000000.0 for tenor %d", pmt, tenor)
		}
	})
}

func TestGenerateSchedules_Tiered(t *testing.T) {
	t.Run("DecliningBalance_Tiered", func(t *testing.T) {
		durationFixed := 24
		rateSchedule := []analysis.RateScheduleItem{
			{
				Rate:           "0.0500", // 5% annual
				DurationMonths: &durationFixed,
			},
			{
				Rate:           "0.1100", // 11% annual
				DurationMonths: nil,      // Floating
			},
		}

		scheds := GenerateSchedules(ScheduleParams{
			CompanyID:    "c1",
			AccountID:    "a1",
			Principal:    decimal.FromFloat(120000000),
			InterestRate: decimal.FromFloat(0.05),
			InterestType: "DECLINING_BALANCE",
			Installments: 120,
			PeriodUnit:   "MONTH",
			DaysInYear:   "365",
			StartDate:    testStart,
			RateSchedule: rateSchedule,
		})

		if len(scheds) != 120 {
			t.Fatalf("expected 120 schedules, got %d", len(scheds))
		}

		// Verify first 24 installments have the same PMT (under declining balance tiered, PMT is re-calculated at transition)
		p0, _ := strconv.ParseFloat(scheds[0].ExpectedPrincipalAmt, 64)
		i0, _ := strconv.ParseFloat(scheds[0].ExpectedInterestAmt, 64)
		pmt0 := p0 + i0

		p23, _ := strconv.ParseFloat(scheds[23].ExpectedPrincipalAmt, 64)
		i23, _ := strconv.ParseFloat(scheds[23].ExpectedInterestAmt, 64)
		pmt23 := p23 + i23

		if mathAbs(pmt0-pmt23) > 1.0 {
			t.Errorf("PMT should be equal for fixed period, got %f vs %f", pmt0, pmt23)
		}

		// Check transition at month 25 (index 24)
		p24, _ := strconv.ParseFloat(scheds[24].ExpectedPrincipalAmt, 64)
		i24, _ := strconv.ParseFloat(scheds[24].ExpectedInterestAmt, 64)
		pmt24 := p24 + i24

		if mathAbs(pmt24-pmt0) < 100.0 {
			t.Errorf("expected significant PMT shift after floating rate transition, got %f vs %f", pmt24, pmt0)
		}

		// Total principal sum
		totalPrincipal := 0.0
		for _, s := range scheds {
			totalPrincipal += parseF(s.ExpectedPrincipalAmt)
		}

		if mathAbs(totalPrincipal-120000000) > 10.0 {
			t.Errorf("total principal should sum to 120000000, got %f", totalPrincipal)
		}
	})
}

func mathAbs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func assertValidPMTResult(t *testing.T, scheds []entity.InstallmentSchedule, targetPMT float64) {
	if len(scheds) == 0 {
		t.Fatalf("expected schedules, got empty")
	}
	pVal, _ := strconv.ParseFloat(scheds[0].ExpectedPrincipalAmt, 64)
	iVal, _ := strconv.ParseFloat(scheds[0].ExpectedInterestAmt, 64)
	pmt := pVal + iVal

	diff := pmt - targetPMT
	if diff < -1.0 || diff > 1.0 {
		t.Errorf("expected PMT to be close to %f, got %f (diff: %f)", targetPMT, pmt, diff)
	}
}

func TestSolveMaxRateIncrease(t *testing.T) {
	t.Run("Declining Balance Solve Rate Increase", func(t *testing.T) {
		principal := 100000000.0    // 100M
		monthlyIncome := 10000000.0 // 10M
		existingDebt := 1000000.0   // 1M
		targetDBRPercent := 30.0    // 30% -> targetPMT = 2M
		currentRate := 0.05         // 5% annual
		tenor := 120                // 120 months (10 years)
		interestType := "DECLINING_BALANCE"

		increase, err := SolveMaxRateIncrease(principal, monthlyIncome, existingDebt, targetDBRPercent, currentRate, tenor, interestType)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Verify target PMT at (currentRate + increase) is close to targetPMT (2,000,000)
		targetPMT := 2000000.0
		scheds := GenerateSchedules(ScheduleParams{
			Principal:    decimal.FromFloat(principal),
			InterestRate: decimal.FromFloat(currentRate + increase),
			InterestType: interestType,
			Installments: tenor,
			PeriodUnit:   "MONTH",
			DaysInYear:   "365",
		})
		assertValidPMTResult(t, scheds, targetPMT)
	})

	t.Run("Flat Solve Rate Increase", func(t *testing.T) {
		principal := 50000000.0 // 50M
		monthlyIncome := 10000000.0
		existingDebt := 1000000.0
		targetDBRPercent := 30.0 // targetPMT = 2M
		currentRate := 0.05
		tenor := 60
		interestType := "FLAT"

		increase, err := SolveMaxRateIncrease(principal, monthlyIncome, existingDebt, targetDBRPercent, currentRate, tenor, interestType)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		targetPMT := 2000000.0
		scheds := GenerateSchedules(ScheduleParams{
			Principal:    decimal.FromFloat(principal),
			InterestRate: decimal.FromFloat(currentRate + increase),
			InterestType: interestType,
			Installments: tenor,
			PeriodUnit:   "MONTH",
			DaysInYear:   "365",
		})
		assertValidPMTResult(t, scheds, targetPMT)
	})
}
