package command

type RecordPaymentCommand struct {
	CompanyID         string
	AccountID         string
	Amount            string
	CurrencyCode      string
	IdempotencyKey    string
	PaymentMethod     string
	PaymentChannel    string
	ExternalReference string
	Metadata          map[string]interface{}
}
