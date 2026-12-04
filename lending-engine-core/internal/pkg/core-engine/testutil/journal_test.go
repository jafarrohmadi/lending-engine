package testutil

import (
	"fmt"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
)

// recorder captures failures so the helper itself can be tested.
type recorder struct {
	testing.TB
	failures []string
}

func (r *recorder) Helper() {}
func (r *recorder) Errorf(format string, args ...any) {
	r.failures = append(r.failures, fmt.Sprintf(format, args...))
}

func entry(lines ...[3]string) *entity.JournalEntry {
	e := entity.BuildJournalEntry("c", "a", "t", "d", time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC))
	for _, l := range lines {
		e.Lines = append(e.Lines, entity.BuildJournalLine(e.ID, l[0], l[1], l[2]))
	}
	return e
}

func TestAssertBalanced(t *testing.T) {
	cases := []struct {
		name  string
		entry *entity.JournalEntry
		ok    bool
	}{
		{"balanced", entry([3]string{"1010", "DEBIT", "5000.0000"}, [3]string{"1000", "CREDIT", "5000"}), true},
		{"split credit", entry([3]string{"1000", "DEBIT", "0.3"}, [3]string{"4000", "CREDIT", "0.1"}, [3]string{"4010", "CREDIT", "0.2"}), true},
		{"unbalanced by 0.0001", entry([3]string{"1010", "DEBIT", "5000.0001"}, [3]string{"1000", "CREDIT", "5000.0000"}), false},
		{"no lines", entry(), false},
		{"nil entry", nil, false},
		{"unknown side", entry([3]string{"1010", "DR", "1"}, [3]string{"1000", "CREDIT", "1"}), false},
		{"negative amount", entry([3]string{"1010", "DEBIT", "-1"}, [3]string{"1000", "CREDIT", "-1"}), false},
		{"invalid amount", entry([3]string{"1010", "DEBIT", "abc"}, [3]string{"1000", "CREDIT", "abc"}), false},
		{"empty GL code", entry([3]string{"", "DEBIT", "1"}, [3]string{"1000", "CREDIT", "1"}), false},
	}
	for _, c := range cases {
		r := &recorder{TB: t}
		AssertBalanced(r, c.entry)
		if c.ok && len(r.failures) > 0 {
			t.Errorf("%s: unexpected failure %v", c.name, r.failures)
		}
		if !c.ok && len(r.failures) == 0 {
			t.Errorf("%s: expected a failure", c.name)
		}
	}

	r := &recorder{TB: t}
	e := entry([3]string{"1010", "DEBIT", "1"}, [3]string{"1000", "CREDIT", "1"})
	e.Lines[1].EntryID = "other"
	AssertBalanced(r, e)
	if len(r.failures) == 0 {
		t.Error("a line belonging to another entry must fail")
	}
}
