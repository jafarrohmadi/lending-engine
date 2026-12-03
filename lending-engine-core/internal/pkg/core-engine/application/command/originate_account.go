package command

type OriginateAccountCommand struct {
	CompanyID        string
	ProductVersionID string
	UserID           string
	CurrencyCode     string
	CreditLimit      string
	BillingCycleDate int
	Metadata         map[string]interface{}
}
