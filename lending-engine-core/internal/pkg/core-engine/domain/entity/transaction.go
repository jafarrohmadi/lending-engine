package entity

import (
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/oklog/ulid/v2"
	// CreditTransaction represents the credit_transactions table (append-only ledger).
)

type CreditTransaction struct {
	ID              string                      `db:"id" json:"id"`
	CompanyID       string                      `db:"company_id" json:"company_id"`
	AccountID       string                      `db:"account_id" json:"account_id"`
	EntryType       valueobject.EntryType       `db:"entry_type" json:"entry_type"`
	TransactionType valueobject.TransactionType `db:"transaction_type" json:"transaction_type"`
	Amount          string                      `db:"amount" json:"amount"`
	CurrencyCode    string                      `db:"currency_code" json:"currency_code"`
	PaymentID       *string                     `db:"payment_id" json:"payment_id,omitempty"`
	DrawdownID      *string                     `db:"drawdown_id" json:"drawdown_id,omitempty"`
	ScheduleID      *string                     `db:"schedule_id" json:"schedule_id,omitempty"`
	StatementID     *string                     `db:"statement_id" json:"statement_id,omitempty"`
	Description     string                      `db:"description" json:"description"`
	// CreatedBy is the id of the user whose request created the transaction; nil for background
	// jobs such as EOD (F-23).
	CreatedBy *string   `db:"created_by" json:"created_by,omitempty"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

func (CreditTransaction) TableName() string {
	return "credit_transactions"
}

func BuildCreditTransaction(companyID, accountID string, entryType valueobject.EntryType, transactionType valueobject.TransactionType, amount, currencyCode, description string) *CreditTransaction {
	return &CreditTransaction{
		ID:              ulid.Make().String(),
		CompanyID:       companyID,
		AccountID:       accountID,
		EntryType:       entryType,
		TransactionType: transactionType,
		Amount:          amount,
		CurrencyCode:    currencyCode,
		Description:     description,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
}
