package service

import (
	"testing"
	"time"
)

func TestComputeDailyInterest(t *testing.T) {
	lastApplied := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name       string
		daysInYear string
		now        time.Time
		wantAmount string
		wantDays   int64
	}{
		{"less than a day", "365", time.Date(2024, 1, 1, 18, 0, 0, 0, time.UTC), "0", 0},
		// 10000 x 0.12 / 365 = 3.28767..., rounded half-up
		{"one day", "365", time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC), "3.2877", 1},
		// 10000 x 0.12 / 360 x 3 = 10 exactly
		{"three days", "360", time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC), "10", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeDailyInterest(m("10000"), m("0.12"), m(tt.daysInYear), lastApplied, tt.now)
			eq(t, "amount", got.Amount, tt.wantAmount)
			if got.DaysPassed != tt.wantDays {
				t.Errorf("DaysPassed = %d, want %d", got.DaysPassed, tt.wantDays)
			}
		})
	}
}

func TestComputePenaltyForPrincipal(t *testing.T) {
	tests := []struct {
		name, due, rate, headroom, want string
	}{
		{"normal", "1000", "0.01", "100", "10"},
		{"clamped to headroom", "1000", "0.05", "20", "20"},
		{"capped out", "1000", "0.01", "0", "0"},
		{"negative headroom", "1000", "0.01", "-5", "0"},
		{"zero due", "0", "0.01", "100", "0"},
		{"rounded half-up", "333.33", "0.0015", "100", "0.5000"}, // 0.499995
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			eq(t, "penalty", ComputePenaltyForPrincipal(m(tt.due), m(tt.rate), m(tt.headroom)), tt.want)
		})
	}
}
