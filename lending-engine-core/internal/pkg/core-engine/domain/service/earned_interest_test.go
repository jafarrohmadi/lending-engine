package service

import (
	"math"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
)

func TestEarnedScheduleInterest_GrowsDailyOverThePeriod(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	due := time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC) // 30 days after start
	s := entity.InstallmentSchedule{StartDate: &start, DueDate: due, ExpectedInterestAmt: "300.0000"}

	cases := []struct {
		name string
		now  time.Time
		want float64
	}{
		{"before the period", start.AddDate(0, 0, -5), 0},
		{"first day", start.Add(10 * time.Hour), 0},
		{"day 10 of 30", start.AddDate(0, 0, 10).Add(15 * time.Hour), 100},
		{"due day", due, 300},
		{"after the due day", due.AddDate(0, 2, 0), 300},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := EarnedScheduleInterest(s, tc.now); math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEarnedScheduleInterest_WithoutStartDateIsEarnedOnTheDueDay(t *testing.T) {
	due := time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC)
	s := entity.InstallmentSchedule{DueDate: due, ExpectedInterestAmt: "50.0000"}

	if got := EarnedScheduleInterest(s, due.AddDate(0, 0, -1)); got != 0 {
		t.Fatalf("before the due day: got %v, want 0", got)
	}
	if got := EarnedScheduleInterest(s, due); got != 50 {
		t.Fatalf("on the due day: got %v, want 50", got)
	}
}
