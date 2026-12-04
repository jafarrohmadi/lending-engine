package aggregate

import (
	"testing"
	"time"
)

// ledger-and-eod 5.3: EOD for a business day earlier than one already processed (a delayed or
// replayed queue message) is skipped; it used to wind days past due back. Reruns on the same day are
// allowed (accruals have same-day guards).
func TestBeginEOD_SkipsEarlierBusinessDays(t *testing.T) {
	acc := &CreditAccount{}
	day := func(d int, h int) time.Time { return time.Date(2027, 1, d, h, 0, 0, 0, time.UTC) }

	if !acc.BeginEOD(day(14, 12)) {
		t.Fatal("first run must proceed")
	}
	if got := acc.LastAccountAppraisalDate; got == nil || !got.Equal(time.Date(2027, 1, 14, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("processed day %v, want 2027-01-14", got)
	}
	if !acc.BeginEOD(day(14, 18)) {
		t.Fatal("a rerun on the same day must proceed")
	}
	if acc.BeginEOD(day(12, 12)) {
		t.Fatal("an earlier day must be skipped")
	}
	if !acc.LastAccountAppraisalDate.Equal(time.Date(2027, 1, 14, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("a skipped run must not move the processed day")
	}
	if !acc.BeginEOD(day(15, 1)) {
		t.Fatal("the next day must proceed")
	}
}
