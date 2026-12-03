package entity

import (
	"time"

	"github.com/oklog/ulid/v2"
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
