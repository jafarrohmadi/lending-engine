package aggregate_test

import (
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBeginEOD_NormalizesTimezonesToUTC(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	est := time.FixedZone("EST", -5*3600)

	t.Run("WIB midnight stored as UTC does not allow earlier UTC day replay", func(t *testing.T) {
		acc := &aggregate.CreditAccount{}
		// 2026-12-04 08:00 +07:00 == 2026-12-04 01:00 UTC -> stored as 2026-12-04 00:00 UTC
		assert.True(t, acc.BeginEOD(time.Date(2026, 12, 4, 8, 0, 0, 0, wib)))
		// Replayed message for 2026-12-03 UTC must be rejected
		assert.False(t, acc.BeginEOD(time.Date(2026, 12, 3, 23, 0, 0, 0, time.UTC)))
		// Same UTC day rerun is allowed
		assert.True(t, acc.BeginEOD(time.Date(2026, 12, 4, 15, 0, 0, 0, time.UTC)))
	})

	t.Run("Negative offset does not skip same-day UTC EOD", func(t *testing.T) {
		acc := &aggregate.CreditAccount{}
		// 2026-12-04 10:00 -05:00 == 2026-12-04 15:00 UTC -> stored as 2026-12-04 00:00 UTC
		assert.True(t, acc.BeginEOD(time.Date(2026, 12, 4, 10, 0, 0, 0, est)))
		assert.True(t, acc.BeginEOD(time.Date(2026, 12, 4, 0, 30, 0, 0, time.UTC)))
	})
}

func TestRestructure_ZerosOldSchedulesSkipsCalculateDueAndPreservesLastInstallmentPMT(t *testing.T) {
	now := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	acc := &aggregate.CreditAccount{
		ID:                            "acc-1",
		CompanyID:                     "comp-1",
		State:                         valueobject.AccountStateActive,
		RepaymentStructure:            string(valueobject.RepaymentStructureInstallment),
		InterestType:                  "DECLINING_BALANCE",
		CurrencyCode:                  "IDR",
		OriginalPrincipal:             "3000000.0000",
		EodBalancePrincipal:           "3000000.0000",
		DuePrincipal:                  "3000000.0000",
		DueInterest:                   "180000.0000",
		InterestRate:                  "0.24",
		RepaymentNumberOfInstallments: 3,
		RepaymentPeriodUnit:           "MONTHS",
		MaxRestructureCount:           3,
		ReamortizationStrategy:        string(valueobject.ReamortizationStrategyLastInstallment),
		DaysInYear:                    "365",
	}

	oldSchedules := []entity.InstallmentSchedule{
		{
			ID:                   "s-1",
			InstallmentNumber:    1,
			DueDate:              now.AddDate(0, -1, 0),
			State:                valueobject.ScheduleStatePending,
			ExpectedPrincipalAmt: "<REDACTED_PHONE>",
			ExpectedInterestAmt:  "60000.0000",
			DuePrincipalAmt:      "<REDACTED_PHONE>",
			DueInterestAmt:       "60000.0000",
			DueFeeAmt:            "0.0000",
			DuePenaltyAmt:        "0.0000",
		},
		{
			ID:                   "s-2",
			InstallmentNumber:    2,
			DueDate:              now.AddDate(0, 1, 0),
			State:                valueobject.ScheduleStatePending,
			ExpectedPrincipalAmt: "<REDACTED_PHONE>",
			ExpectedInterestAmt:  "40000.0000",
			DuePrincipalAmt:      "<REDACTED_PHONE>",
			DueInterestAmt:       "40000.0000",
			DueFeeAmt:            "0.0000",
			DuePenaltyAmt:        "0.0000",
		},
	}

	newSchedules, err := acc.Restructure(oldSchedules, now, "0.18", 4, "")
	require.NoError(t, err)
	require.Len(t, newSchedules, 4)

	// Old schedules must be RESTRUCTURED with zeroed Due* and never resurrected by CalculateDue
	for i := range oldSchedules {
		assert.Equal(t, valueobject.ScheduleStateRestructured, oldSchedules[i].State)
		assert.Equal(t, "0.0000", oldSchedules[i].DuePrincipalAmt)
		assert.Equal(t, "0.0000", oldSchedules[i].DueInterestAmt)
		oldSchedules[i].CalculateDue(now.AddDate(0, 6, 0))
		assert.Equal(t, valueobject.ScheduleStateRestructured, oldSchedules[i].State)
		assert.Equal(t, 0, oldSchedules[i].DaysPastDue)
	}

	// ReamortizationStrategyLastInstallment must NOT dump 100% of principal into installment 1
	assert.NotEqual(t, "3000000.0000", newSchedules[0].ExpectedPrincipalAmt)
	assert.NotEqual(t, "0.0000", newSchedules[1].ExpectedPrincipalAmt)

	// UpdateDueAmounts over combined schedules must only count the new schedules
	all := append(oldSchedules, newSchedules...)
	acc.UpdateDueAmounts(all)
	assert.Equal(t, "3000000.0000", acc.DuePrincipal)
}
