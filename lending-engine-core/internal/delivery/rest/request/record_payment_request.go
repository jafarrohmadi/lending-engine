package request

type RecordPaymentRequest struct {
	CompanyID         string                 `json:"-"`
	IdempotencyKey    string                 `json:"-"`
	Amount            string                 `json:"amount" validate:"required"`
	CurrencyCode      string                 `json:"currency_code" validate:"required,len=3"`
	PaymentMethod     string                 `json:"payment_method" validate:"required"`
	PaymentChannel    string                 `json:"payment_channel" validate:"required"`
	ExternalReference string                 `json:"external_reference,omitempty"`
	Metadata          map[string]interface{} `json:"metadata,omitempty"`
}
