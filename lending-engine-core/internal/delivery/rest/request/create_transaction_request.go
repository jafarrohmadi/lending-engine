package request

type CreateTransactionRequest struct {
	CompanyID       string `json:"-"`
	AccountID       string `json:"account_id" validate:"required"`
	EntryType       string `json:"entry_type" validate:"required"`
	TransactionType string `json:"transaction_type" validate:"required"`
	Amount          string `json:"amount" validate:"required"`
	CurrencyCode    string `json:"currency_code" validate:"required,len=3"`
	Description     string `json:"description,omitempty"`
}
