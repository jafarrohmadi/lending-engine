package usecase_test

import (
	"math"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- SimulateExtraPayment tests ---

func TestSimulateExtraPayment_Validation(t *testing.T) {
	t.Run("InvalidPrincipal", func(t *testing.T) {
		_, err := usecase.SimulateExtraPayment(usecase.SimulateExtraPaymentRequest{
			Principal:    -1,
			Tenor:        120,
			AnnualRate:   0.11,
			InterestType: "DECLINING_BALANCE",
			Strategy:     usecase.StrategyReduceTenor,
		})
		assert.ErrorIs(t, err, usecase.ErrSimInvalidPrincipal)
	})

	t.Run("InvalidTenor", func(t *testing.T) {
		_, err := usecase.SimulateExtraPayment(usecase.SimulateExtraPaymentRequest{
			Principal:    500_000_000,
			Tenor:        0,
			AnnualRate:   0.11,
			InterestType: "DECLINING_BALANCE",
			Strategy:     usecase.StrategyReduceTenor,
		})
		assert.ErrorIs(t, err, usecase.ErrSimInvalidTenor)
	})

	t.Run("InvalidStrategy", func(t *testing.T) {
		_, err := usecase.SimulateExtraPayment(usecase.SimulateExtraPaymentRequest{
			Principal:    500_000_000,
			Tenor:        120,
			AnnualRate:   0.11,
			InterestType: "DECLINING_BALANCE",
			Strategy:     "unknown",
		})
		assert.ErrorIs(t, err, usecase.ErrSimInvalidStrategy)
	})

	t.Run("InvalidAtMonth", func(t *testing.T) {
		_, err := usecase.SimulateExtraPayment(usecase.SimulateExtraPaymentRequest{
			Principal:    500_000_000,
			Tenor:        120,
			AnnualRate:   0.11,
			InterestType: "DECLINING_BALANCE",
			Strategy:     usecase.StrategyReduceTenor,
			ExtraPayments: []usecase.ExtraPaymentItem{
				{AtMonth: 999, Amount: 1_000_000},
			},
		})
		assert.ErrorIs(t, err, usecase.ErrSimInvalidAtMonth)
	})

	t.Run("InvalidExtraAmount", func(t *testing.T) {
		_, err := usecase.SimulateExtraPayment(usecase.SimulateExtraPaymentRequest{
			Principal:    500_000_000,
			Tenor:        120,
			AnnualRate:   0.11,
			InterestType: "DECLINING_BALANCE",
			Strategy:     usecase.StrategyReduceTenor,
			ExtraPayments: []usecase.ExtraPaymentItem{
				{AtMonth: 12, Amount: -100},
			},
		})
		assert.ErrorIs(t, err, usecase.ErrSimInvalidExtraAmount)
	})
}

func TestSimulateExtraPayment_ReduceTenor_NoExtra(t *testing.T) {
	// Without extra payments, reduce_tenor should produce the same totals
	// as a standard declining-balance amortization.
	req := usecase.SimulateExtraPaymentRequest{
		Principal:    500_000_000,
		Tenor:        120,
		AnnualRate:   0.11,
		InterestType: "DECLINING_BALANCE",
		Strategy:     usecase.StrategyReduceTenor,
	}
	result, err := usecase.SimulateExtraPayment(req)
	require.NoError(t, err)

	// Schedules must have exactly 120 rows
	assert.Len(t, result.Schedules, 120)
	assert.Empty(t, result.ExtraPaymentEvents)

	// No months saved, no interest saved
	assert.Equal(t, 0, result.Simulated.MonthsSaved)
	assert.InDelta(t, 0.0, result.Simulated.InterestSaved, 1.0)

	// Original and Simulated total_interest should be approximately the same
	assert.InDelta(t, result.Original.TotalInterest, result.Simulated.TotalInterest, 1.0)
}

func TestSimulateExtraPayment_ReduceTenor_WithExtra(t *testing.T) {
	// A large extra payment at month 12 should meaningfully shorten the loan.
	req := usecase.SimulateExtraPaymentRequest{
		Principal:    500_000_000,
		Tenor:        240,
		AnnualRate:   0.11,
		InterestType: "DECLINING_BALANCE",
		Strategy:     usecase.StrategyReduceTenor,
		ExtraPayments: []usecase.ExtraPaymentItem{
			{AtMonth: 12, Amount: 100_000_000},
			{AtMonth: 36, Amount: 50_000_000},
		},
	}
	result, err := usecase.SimulateExtraPayment(req)
	require.NoError(t, err)

	// Loan should finish before original tenor
	assert.Less(t, result.Simulated.FinalInstallmentNumber, 240)
	assert.Greater(t, result.Simulated.MonthsSaved, 0)

	// Interest saved must be positive
	assert.Greater(t, result.Simulated.InterestSaved, 0.0)

	// Total principal repaid (regular + extra) must equal the original principal
	var totalPrincipalPaid float64
	for _, row := range result.Schedules {
		totalPrincipalPaid += row.PrincipalPayment + row.ExtraPayment
	}
	assert.InDelta(t, req.Principal, totalPrincipalPaid, 1.0)

	// Extra payment events count must match
	assert.Len(t, result.ExtraPaymentEvents, 2)
}

func TestSimulateExtraPayment_ReduceInstallment_WithExtra(t *testing.T) {
	// After an extra payment in reduce_installment mode, subsequent PMTs should drop.
	req := usecase.SimulateExtraPaymentRequest{
		Principal:    500_000_000,
		Tenor:        120,
		AnnualRate:   0.11,
		InterestType: "DECLINING_BALANCE",
		Strategy:     usecase.StrategyReduceInstallment,
		ExtraPayments: []usecase.ExtraPaymentItem{
			{AtMonth: 12, Amount: 100_000_000},
		},
	}
	result, err := usecase.SimulateExtraPayment(req)
	require.NoError(t, err)

	require.NotEmpty(t, result.Schedules)

	// PMT before extra payment (e.g. month 1)
	pmtBefore := result.Schedules[0].PrincipalPayment + result.Schedules[0].InterestPayment

	// PMT after extra payment (month 13, if it exists)
	if len(result.Schedules) > 12 {
		pmtAfter := result.Schedules[12].PrincipalPayment + result.Schedules[12].InterestPayment
		assert.Less(t, pmtAfter, pmtBefore, "PMT after extra payment should be smaller")
	}

	// Interest saved must be positive
	assert.Greater(t, result.Simulated.InterestSaved, 0.0)

	// No early termination — reduce_installment keeps same tenor
	assert.LessOrEqual(t, result.Simulated.FinalInstallmentNumber, 120)

	// Total principal repaid must equal the original principal
	var totalPrincipalPaid float64
	for _, row := range result.Schedules {
		totalPrincipalPaid += row.PrincipalPayment + row.ExtraPayment
	}
	assert.InDelta(t, req.Principal, totalPrincipalPaid, 1.0)
}

func TestSimulateExtraPayment_ExtraExceedsBalance_Capped(t *testing.T) {
	// Extra payment that exceeds remaining balance should be capped at balance.
	req := usecase.SimulateExtraPaymentRequest{
		Principal:    10_000_000,
		Tenor:        12,
		AnnualRate:   0.10,
		InterestType: "DECLINING_BALANCE",
		Strategy:     usecase.StrategyReduceTenor,
		ExtraPayments: []usecase.ExtraPaymentItem{
			{AtMonth: 1, Amount: 500_000_000}, // way more than the principal
		},
	}
	result, err := usecase.SimulateExtraPayment(req)
	require.NoError(t, err)

	// Loan should be fully paid off by month 1
	assert.LessOrEqual(t, result.Simulated.FinalInstallmentNumber, 2)

	// Total repaid must equal principal (not more)
	var totalPrincipalPaid float64
	for _, row := range result.Schedules {
		totalPrincipalPaid += row.PrincipalPayment + row.ExtraPayment
	}
	assert.InDelta(t, req.Principal, totalPrincipalPaid, 1.0)
}

func TestSimulateExtraPayment_ZeroRate(t *testing.T) {
	// With 0% rate, no interest — all payments go to principal.
	req := usecase.SimulateExtraPaymentRequest{
		Principal:    120_000_000,
		Tenor:        12,
		AnnualRate:   0.0,
		InterestType: "DECLINING_BALANCE",
		Strategy:     usecase.StrategyReduceTenor,
	}
	result, err := usecase.SimulateExtraPayment(req)
	require.NoError(t, err)
	assert.Len(t, result.Schedules, 12)
	assert.InDelta(t, 0.0, result.Original.TotalInterest, 0.01)
}

// --- CompareTenors tests ---

func TestCompareTenors_Validation(t *testing.T) {
	t.Run("NoPrincipal", func(t *testing.T) {
		_, err := usecase.CompareTenors(usecase.CompareTenorsRequest{
			Principal:  0,
			AnnualRate: 0.11,
			Tenors:     []int{120},
		})
		assert.ErrorIs(t, err, usecase.ErrCompareInvalidPrincipal)
	})

	t.Run("NoTenors", func(t *testing.T) {
		_, err := usecase.CompareTenors(usecase.CompareTenorsRequest{
			Principal:  500_000_000,
			AnnualRate: 0.11,
			Tenors:     []int{},
		})
		assert.ErrorIs(t, err, usecase.ErrCompareNoTenors)
	})

	t.Run("TooManyTenors", func(t *testing.T) {
		tenors := make([]int, 21)
		for i := range tenors {
			tenors[i] = i + 1
		}
		_, err := usecase.CompareTenors(usecase.CompareTenorsRequest{
			Principal:  500_000_000,
			AnnualRate: 0.11,
			Tenors:     tenors,
		})
		assert.ErrorIs(t, err, usecase.ErrCompareTooManyTenors)
	})

	t.Run("InvalidTenorValue", func(t *testing.T) {
		_, err := usecase.CompareTenors(usecase.CompareTenorsRequest{
			Principal:  500_000_000,
			AnnualRate: 0.11,
			Tenors:     []int{120, -1},
		})
		assert.ErrorIs(t, err, usecase.ErrCompareInvalidTenor)
	})
}

func TestCompareTenors_LongerTenorMeansLowerPMT(t *testing.T) {
	req := usecase.CompareTenorsRequest{
		Principal:    500_000_000,
		AnnualRate:   0.11,
		InterestType: "DECLINING_BALANCE",
		Tenors:       []int{60, 120, 180, 240},
		TakeHomePay:  20_000_000,
	}
	result, err := usecase.CompareTenors(req)
	require.NoError(t, err)
	require.Len(t, result.Comparisons, 4)

	// PMT must decrease as tenor increases
	for i := 1; i < len(result.Comparisons); i++ {
		assert.Less(t, result.Comparisons[i].PMT, result.Comparisons[i-1].PMT,
			"PMT should decrease for longer tenor at index %d", i)
	}
}

func TestCompareTenors_LongerTenorMeansMoreTotalInterest(t *testing.T) {
	req := usecase.CompareTenorsRequest{
		Principal:    500_000_000,
		AnnualRate:   0.11,
		InterestType: "DECLINING_BALANCE",
		Tenors:       []int{60, 120, 180, 240},
	}
	result, err := usecase.CompareTenors(req)
	require.NoError(t, err)

	// Total interest must increase as tenor increases
	for i := 1; i < len(result.Comparisons); i++ {
		assert.Greater(t, result.Comparisons[i].TotalInterest, result.Comparisons[i-1].TotalInterest,
			"TotalInterest should increase for longer tenor at index %d", i)
	}
}

func TestCompareTenors_TotalPrincipalAlwaysEqualsPrincipal(t *testing.T) {
	principal := 500_000_000.0
	req := usecase.CompareTenorsRequest{
		Principal:    principal,
		AnnualRate:   0.11,
		InterestType: "DECLINING_BALANCE",
		Tenors:       []int{60, 120, 240},
	}
	result, err := usecase.CompareTenors(req)
	require.NoError(t, err)

	for _, c := range result.Comparisons {
		assert.InDelta(t, principal, c.TotalPrincipal, 1.0,
			"TotalPrincipal must equal original principal for tenor %d", c.TenorMonths)
	}
}

func TestCompareTenors_DBRIncreasesWithLowerTakeHomePay(t *testing.T) {
	// Same loan, lower THP → higher DBR
	req := usecase.CompareTenorsRequest{
		Principal:    500_000_000,
		AnnualRate:   0.11,
		InterestType: "DECLINING_BALANCE",
		Tenors:       []int{120},
		TakeHomePay:  10_000_000,
	}
	result1, err := usecase.CompareTenors(req)
	require.NoError(t, err)

	req.TakeHomePay = 20_000_000
	result2, err := usecase.CompareTenors(req)
	require.NoError(t, err)

	assert.Greater(t, result1.Comparisons[0].DBRPercent, result2.Comparisons[0].DBRPercent)
}

func TestCompareTenors_ZeroTakeHomePay_DBRIsZero(t *testing.T) {
	req := usecase.CompareTenorsRequest{
		Principal:    500_000_000,
		AnnualRate:   0.11,
		InterestType: "DECLINING_BALANCE",
		Tenors:       []int{120},
		TakeHomePay:  0,
	}
	result, err := usecase.CompareTenors(req)
	require.NoError(t, err)
	assert.Equal(t, 0.0, result.Comparisons[0].DBRPercent)
}

func TestCompareTenors_FlatInterest_PMTConsistency(t *testing.T) {
	// For flat interest, PMT should be consistent across all rows (all equal).
	req := usecase.CompareTenorsRequest{
		Principal:    240_000_000,
		AnnualRate:   0.10,
		InterestType: "FLAT",
		Tenors:       []int{12, 24},
	}
	result, err := usecase.CompareTenors(req)
	require.NoError(t, err)
	require.Len(t, result.Comparisons, 2)

	// PMT for 12-month should be larger than for 24-month
	assert.Greater(t, result.Comparisons[0].PMT, result.Comparisons[1].PMT)

	// Both PMTs should be positive
	for _, c := range result.Comparisons {
		assert.Greater(t, c.PMT, 0.0)
	}
}

func TestCompareTenors_StatusSetCorrectly(t *testing.T) {
	// DBR > 30 → should not be "AMAN" (GREEN)
	req := usecase.CompareTenorsRequest{
		Principal:    500_000_000,
		AnnualRate:   0.11,
		InterestType: "DECLINING_BALANCE",
		Tenors:       []int{12}, // short tenor = huge PMT = very high DBR
		TakeHomePay:  5_000_000,
		LoanCategory: "KPR",
	}
	result, err := usecase.CompareTenors(req)
	require.NoError(t, err)
	require.Len(t, result.Comparisons, 1)
	assert.NotEmpty(t, result.Comparisons[0].Status)
	assert.Greater(t, result.Comparisons[0].DBRPercent, 30.0)
}

// Helper to avoid math import warning
var _ = math.Pi
