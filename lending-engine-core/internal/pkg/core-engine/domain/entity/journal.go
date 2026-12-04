package entity

import (
	"errors"
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/crediq/core/pkg/util/decimal"
)

type JournalEntry struct {
	ID            string        `db:"id" json:"id"`
	CompanyID     string        `db:"company_id" json:"company_id"`
	AccountID     string        `db:"account_id" json:"account_id"`
	TransactionID string        `db:"transaction_id" json:"transaction_id"`
	EntryDate     time.Time     `db:"entry_date" json:"entry_date"`
	Description   string        `db:"description" json:"description"`
	CreatedAt     time.Time     `db:"created_at" json:"created_at"`
	Lines         []JournalLine `db:"-" json:"lines,omitempty"`
}

func (JournalEntry) TableName() string {
	return "journal_entries"
}

type JournalLine struct {
	ID            string    `db:"id" json:"id"`
	EntryID       string    `db:"entry_id" json:"entry_id"`
	GLAccountCode string    `db:"gl_account_code" json:"gl_account_code"`
	EntryType     string    `db:"entry_type" json:"entry_type"` // 'DEBIT' or 'CREDIT'
	Amount        string    `db:"amount" json:"amount"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}

func (JournalLine) TableName() string {
	return "journal_lines"
}

func BuildJournalEntry(companyID, accountID, transactionID, description string, entryDate time.Time) *JournalEntry {
	return &JournalEntry{
		ID:            ulid.Make().String(),
		CompanyID:     companyID,
		AccountID:     accountID,
		TransactionID: transactionID,
		EntryDate:     entryDate,
		Description:   description,
		CreatedAt:     time.Now(),
	}
}

func BuildJournalLine(entryID, glAccountCode, entryType, amount string) JournalLine {
	return JournalLine{
		ID:            ulid.Make().String(),
		EntryID:       entryID,
		GLAccountCode: glAccountCode,
		EntryType:     entryType,
		Amount:        amount,
		CreatedAt:     time.Now(),
	}
}

// ErrUnbalancedJournal is returned for a journal entry that is not a valid double entry.
var ErrUnbalancedJournal = errors.New("journal entry is not a balanced double entry")

// Validate checks that the entry is a valid double entry: it has lines, every line belongs to it,
// names a GL code, is DEBIT or CREDIT with a non-negative decimal amount, and debits equal credits
// exactly. The repository calls it before writing; the database enforces the same at commit.
func (e *JournalEntry) Validate() error {
	if e == nil {
		return fmt.Errorf("%w: entry is nil", ErrUnbalancedJournal)
	}
	if len(e.Lines) == 0 {
		return fmt.Errorf("%w: entry %s has no lines", ErrUnbalancedJournal, e.ID)
	}
	debits, credits := decimal.Zero(), decimal.Zero()
	for i, l := range e.Lines {
		if l.EntryID != e.ID {
			return fmt.Errorf("%w: line %d belongs to entry %q, not %q", ErrUnbalancedJournal, i, l.EntryID, e.ID)
		}
		if l.GLAccountCode == "" {
			return fmt.Errorf("%w: line %d has no GL account code", ErrUnbalancedJournal, i)
		}
		amount, err := decimal.Parse(l.Amount)
		if err != nil {
			return fmt.Errorf("%w: line %d amount %q: %v", ErrUnbalancedJournal, i, l.Amount, err)
		}
		if amount.IsNegative() {
			return fmt.Errorf("%w: line %d amount %s is negative", ErrUnbalancedJournal, i, l.Amount)
		}
		switch l.EntryType {
		case "DEBIT":
			debits = debits.Add(amount)
		case "CREDIT":
			credits = credits.Add(amount)
		default:
			return fmt.Errorf("%w: line %d side %q is neither DEBIT nor CREDIT", ErrUnbalancedJournal, i, l.EntryType)
		}
	}
	if !debits.Equal(credits) {
		return fmt.Errorf("%w: entry %s debits %s, credits %s", ErrUnbalancedJournal, e.ID, decimal.Format(debits), decimal.Format(credits))
	}
	return nil
}
