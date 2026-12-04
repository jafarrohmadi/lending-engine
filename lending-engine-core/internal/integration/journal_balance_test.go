//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

// The ledger must be double-entry: in every journal entry the debits equal the credits. Until now
// only the Go code that builds entries kept this true; the database accepted anything. The check
// runs at commit, so the lines of one entry can be inserted one by one inside a transaction.
func TestJournal_DatabaseRefusesUnbalancedEntries(t *testing.T) {
	db := newTestDB(t)
	bg := context.Background()
	product := seedCompanyAndProduct(t, db, "co-a")
	acc := newAccount("co-a", product)
	require.NoError(t, repository.NewAccountRepository(db).Create(bg, acc))

	newTxn := func() string {
		txn := entity.BuildCreditTransaction("co-a", acc.ID, valueobject.EntryTypeDebit, valueobject.TransactionTypeDisbursement, "100.0000", "IDR", "x")
		require.NoError(t, repository.NewTransactionRepository(db).Create(bg, txn))
		return txn.ID
	}
	post := func(lines ...[3]string) error {
		entry := entity.BuildJournalEntry("co-a", acc.ID, newTxn(), "test", time.Now())
		for _, l := range lines {
			entry.Lines = append(entry.Lines, entity.BuildJournalLine(entry.ID, l[0], l[1], l[2]))
		}
		tx, err := db.BeginTxx(bg, nil)
		require.NoError(t, err)
		if err := repository.NewJournalRepository(tx).Create(bg, entry); err != nil {
			_ = tx.Rollback()
			return err
		}
		return tx.Commit()
	}

	t.Run("balanced entry is stored", func(t *testing.T) {
		require.NoError(t, post(
			[3]string{"1201", "DEBIT", "100.0000"},
			[3]string{"1001", "CREDIT", "100.0000"},
		))
	})

	t.Run("several lines that balance are stored", func(t *testing.T) {
		require.NoError(t, post(
			[3]string{"1001", "DEBIT", "150.0000"},
			[3]string{"1201", "CREDIT", "100.0000"},
			[3]string{"4001", "CREDIT", "50.0000"},
		))
	})

	t.Run("debits above credits are refused", func(t *testing.T) {
		require.Error(t, post(
			[3]string{"1201", "DEBIT", "100.0000"},
			[3]string{"1001", "CREDIT", "99.9999"},
		))
	})

	t.Run("one-sided entry is refused", func(t *testing.T) {
		require.Error(t, post([3]string{"1201", "DEBIT", "100.0000"}))
	})

	t.Run("entry with no lines is refused", func(t *testing.T) {
		require.Error(t, post())
	})

	t.Run("unknown side is refused", func(t *testing.T) {
		require.Error(t, post(
			[3]string{"1201", "DR", "100.0000"},
			[3]string{"1001", "CR", "100.0000"},
		))
	})

	t.Run("negative amount is refused", func(t *testing.T) {
		require.Error(t, post(
			[3]string{"1201", "DEBIT", "-100.0000"},
			[3]string{"1001", "CREDIT", "-100.0000"},
		))
	})

	t.Run("changing a stored line so the entry no longer balances is refused", func(t *testing.T) {
		var lineID string
		require.NoError(t, db.Get(&lineID, `SELECT id FROM journal_lines WHERE entry_type='DEBIT' ORDER BY created_at LIMIT 1`))
		_, err := db.Exec(`UPDATE journal_lines SET amount = amount + 1 WHERE id = $1`, lineID)
		require.Error(t, err)
	})

	t.Run("only refused entries are missing", func(t *testing.T) {
		require.Equal(t, 2, countEntries(t, db))
	})
}

func countEntries(t *testing.T, db *sqlx.DB) int {
	t.Helper()
	var n int
	require.NoError(t, db.Get(&n, `SELECT count(*) FROM journal_entries`))
	return n
}
