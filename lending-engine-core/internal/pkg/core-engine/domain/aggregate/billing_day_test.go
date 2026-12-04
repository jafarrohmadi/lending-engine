package aggregate

import (
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
)

func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 23, 30, 0, 0, time.UTC)
}

// F-18: a cycle day that does not exist in a short month used to mean no statement that month.
func TestIsBillingDay(t *testing.T) {
	tests := []struct {
		name  string
		now   time.Time
		cycle int
		want  bool
	}{
		{"ordinary day matches", day(2026, time.March, 15), 15, true},
		{"ordinary day does not match", day(2026, time.March, 14), 15, false},
		{"31st exists in January", day(2026, time.January, 31), 31, true},
		{"31st in April falls on the 30th", day(2026, time.April, 30), 31, true},
		{"31st in April is not the 29th", day(2026, time.April, 29), 31, false},
		{"29th in a common-year February falls on the 28th", day(2026, time.February, 28), 29, true},
		{"29th in a leap-year February is the 29th", day(2028, time.February, 29), 29, true},
		{"30th in a leap-year February falls on the 29th", day(2028, time.February, 29), 30, true},
		{"30th in a leap-year February is not the 28th", day(2028, time.February, 28), 30, false},
		{"zero is never a billing day", day(2026, time.March, 1), 0, false},
		{"negative is never a billing day", day(2026, time.March, 1), -1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsBillingDay(tt.now, tt.cycle); got != tt.want {
				t.Fatalf("IsBillingDay(%s, %d) = %v, want %v", tt.now.Format("2006-01-02"), tt.cycle, got, tt.want)
			}
		})
	}
}

func TestHasStatementOnDay(t *testing.T) {
	now := day(2026, time.March, 15)
	issued := []entity.BillingStatement{{StatementDate: time.Date(2026, time.March, 15, 1, 0, 0, 0, time.UTC)}}
	if !HasStatementOnDay(issued, now) {
		t.Fatal("a statement issued earlier the same day must be found")
	}
	if HasStatementOnDay(issued, day(2026, time.March, 16)) {
		t.Fatal("the next day has no statement yet")
	}
	if HasStatementOnDay(nil, now) {
		t.Fatal("no statements, none on the day")
	}
}
