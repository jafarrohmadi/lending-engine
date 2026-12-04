// Package testutil holds assertions shared by tests. It is imported only from _test.go files.
package testutil

import (
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/pkg/util/decimal"
)

// AssertBalanced fails the test unless entry is a valid double-entry journal: it is not nil, has
// lines, every line belongs to the entry, names a GL code, is DEBIT or CREDIT with an amount that is
// a non-negative decimal, and the debits equal the credits exactly. The same rules are enforced by
// the database at commit (migration 000010).
func AssertBalanced(t testing.TB, entry *entity.JournalEntry) {
	t.Helper()
	if entry == nil {
		t.Errorf("journal entry is nil")
		return
	}
	if len(entry.Lines) == 0 {
		t.Errorf("journal entry %s has no lines", entry.ID)
		return
	}
	var debits, credits []decimal.Money
	for i, l := range entry.Lines {
		if l.EntryID != entry.ID {
			t.Errorf("line %d belongs to entry %q, not %q", i, l.EntryID, entry.ID)
		}
		if l.GLAccountCode == "" {
			t.Errorf("line %d has no GL account code", i)
		}
		amount, err := decimal.Parse(l.Amount)
		if err != nil {
			t.Errorf("line %d amount %q: %v", i, l.Amount, err)
			continue
		}
		if amount.IsNegative() {
			t.Errorf("line %d amount %s is negative", i, l.Amount)
		}
		switch l.EntryType {
		case "DEBIT":
			debits = append(debits, amount)
		case "CREDIT":
			credits = append(credits, amount)
		default:
			t.Errorf("line %d side %q is neither DEBIT nor CREDIT", i, l.EntryType)
		}
	}
	d, c := decimal.Sum(debits...), decimal.Sum(credits...)
	if !d.Equal(c) {
		t.Errorf("journal entry %s is unbalanced: debits %s, credits %s", entry.ID, decimal.Format(d), decimal.Format(c))
	}
}
