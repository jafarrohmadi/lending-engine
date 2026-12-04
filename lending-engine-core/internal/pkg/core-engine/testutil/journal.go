// Package testutil holds assertions shared by tests. It is imported only from _test.go files.
package testutil

import (
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
)

// AssertBalanced fails the test unless entry is a valid double-entry journal, by the same rules the
// repository applies before writing (entity.JournalEntry.Validate) and the database enforces at
// commit (migration 000010).
func AssertBalanced(t testing.TB, entry *entity.JournalEntry) {
	t.Helper()
	if err := entry.Validate(); err != nil {
		t.Errorf("%v", err)
	}
}
