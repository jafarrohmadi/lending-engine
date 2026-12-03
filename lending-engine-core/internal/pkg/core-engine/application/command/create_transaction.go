package command

type CreateTransactionCommand struct {
	CompanyID       string
	AccountID       string
	EntryType       string
	TransactionType string
	Amount          string
	CurrencyCode    string
	Description     string
}
