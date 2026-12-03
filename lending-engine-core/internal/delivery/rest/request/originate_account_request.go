package request

type OriginateAccountRequest struct {
	CompanyID        string                 `json:"-"`
	ProductVersionID string                 `json:"credit_product_id" validate:"required"`
	UserID           string                 `json:"user_id" validate:"required"`
	CurrencyCode     string                 `json:"currency_code" validate:"required,len=3"`
	CreditLimit      string                 `json:"credit_limit" validate:"required"`
	BillingCycleDate int                    `json:"billing_cycle_date,omitempty"`
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
}
