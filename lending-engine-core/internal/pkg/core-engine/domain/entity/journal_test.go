package entity

import (
	"testing"
	"time"
)

func journalWith(lines ...[3]string) *JournalEntry {
	e := BuildJournalEntry("c", "a", "t", "d", time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC))
	for _, l := range lines {
		e.Lines = append(e.Lines, BuildJournalLine(e.ID, l[0], l[1], l[2]))
	}
	return e
}

// ledger-and-eod 4.6: a journal entry is checked before it is written, so an unbalanced entry is an
// error in Go and not only a failed commit in the database (migration 000010).
func TestJournalEntry_Validate(t *testing.T) {
	cases := []struct {
		name  string
		entry *JournalEntry
		ok    bool
	}{
		{"balanced", journalWith([3]string{"1010", "DEBIT", "5000.0000"}, [3]string{"1000", "CREDIT", "5000"}), true},
		{"split", journalWith([3]string{"1000", "DEBIT", "0.3"}, [3]string{"4000", "CREDIT", "0.1"}, [3]string{"4010", "CREDIT", "0.2"}), true},
		{"unbalanced by 0.0001", journalWith([3]string{"1010", "DEBIT", "5000.0001"}, [3]string{"1000", "CREDIT", "5000"}), false},
		{"no lines", journalWith(), false},
		{"unknown side", journalWith([3]string{"1010", "DR", "1"}, [3]string{"1000", "CREDIT", "1"}), false},
		{"negative", journalWith([3]string{"1010", "DEBIT", "-1"}, [3]string{"1000", "CREDIT", "-1"}), false},
		{"not a number", journalWith([3]string{"1010", "DEBIT", "x"}, [3]string{"1000", "CREDIT", "x"}), false},
		{"empty GL code", journalWith([3]string{"", "DEBIT", "1"}, [3]string{"1000", "CREDIT", "1"}), false},
	}
	for _, c := range cases {
		if err := c.entry.Validate(); (err == nil) != c.ok {
			t.Errorf("%s: Validate() = %v, want ok=%v", c.name, err, c.ok)
		}
	}
	e := journalWith([3]string{"1010", "DEBIT", "1"}, [3]string{"1000", "CREDIT", "1"})
	e.Lines[1].EntryID = "other"
	if e.Validate() == nil {
		t.Error("a line of another entry must fail")
	}
	var nilEntry *JournalEntry
	if nilEntry.Validate() == nil {
		t.Error("nil entry must fail")
	}
}
