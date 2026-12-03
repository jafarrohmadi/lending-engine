package service

import (
	"testing"
	"time"
)

func TestComputeDailyInterest(t *testing.T) {
	lastApplied := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		principal  float64
		annualRate float64
		daysInYear float64
		now        time.Time
		wantAmount float64
		wantDays   float64
	}{
		{
			name:       "Less than a day passed",
			principal:  10000,
			annualRate: 0.12,
			daysInYear: 365,
			now:        time.Date(2024, 1, 1, 18, 0, 0, 0, time.UTC),
			wantAmount: 0,
			wantDays:   0,
		},
		{
			name:       "Exactly 1 day passed",
			principal:  10000,
			annualRate: 0.12,
			daysInYear: 365,
			now:        time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC),
			wantAmount: 10000 * (0.12 / 365.0) * 1.0,
			wantDays:   1.0,
		},
		{
			name:       "3 days passed",
			principal:  10000,
			annualRate: 0.12,
			daysInYear: 360,
			now:        time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC),
			wantAmount: 10000 * (0.12 / 360.0) * 3.0,
			wantDays:   3.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeDailyInterest(tt.principal, tt.annualRate, tt.daysInYear, lastApplied, tt.now)
			diff := got.Amount - tt.wantAmount
			if diff < 0 {
				diff = -diff
			}
			if diff > 1e-9 {
				t.Errorf("ComputeDailyInterest() Amount = %v, want %v", got.Amount, tt.wantAmount)
			}
			if got.DaysPassed != tt.wantDays {
				t.Errorf("ComputeDailyInterest() DaysPassed = %v, want %v", got.DaysPassed, tt.wantDays)
			}
		})
	}
}

func TestComputePenaltyForPrincipal(t *testing.T) {
	tests := []struct {
		name         string
		duePrincipal float64
		penaltyRate  float64
		capHeadroom  float64
		want         float64
	}{
		{
			name:         "Normal penalty accrual",
			duePrincipal: 1000,
			penaltyRate:  0.01,
			capHeadroom:  100,
			want:         10,
		},
		{
			name:         "Clamped to cap headroom",
			duePrincipal: 1000,
			penaltyRate:  0.05,
			capHeadroom:  20,
			want:         20,
		},
		{
			name:         "Capped out completely",
			duePrincipal: 1000,
			penaltyRate:  0.01,
			capHeadroom:  0,
			want:         0,
		},
		{
			name:         "Negative headroom clamped to 0",
			duePrincipal: 1000,
			penaltyRate:  0.01,
			capHeadroom:  -5,
			want:         0,
		},
		{
			name:         "Zero or negative due principal",
			duePrincipal: 0,
			penaltyRate:  0.01,
			capHeadroom:  100,
			want:         0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputePenaltyForPrincipal(tt.duePrincipal, tt.penaltyRate, tt.capHeadroom)
			if got != tt.want {
				t.Errorf("ComputePenaltyForPrincipal() = %v, want %v", got, tt.want)
			}
		})
	}
}
