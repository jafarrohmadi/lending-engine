package view

import "time"

type TransactionView struct {
	ID              string
	CompanyID       string
	AccountID       string
	EntryType       string
	TransactionType string
	Amount          string
	CurrencyCode    string
	CreatedBy       *string
	CreatedAt       time.Time
}
