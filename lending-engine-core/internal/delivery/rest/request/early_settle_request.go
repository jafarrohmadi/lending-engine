package request

type EarlySettleRequest struct {
	CompanyID         string `json:"-"`
	IdempotencyKey    string `json:"-"`
	Amount            string `json:"amount" validate:"required"`
	PaymentMethod     string `json:"payment_method" validate:"required"`
	PaymentChannel    string `json:"payment_channel" validate:"required"`
	ExternalReference string `json:"external_reference,omitempty"`
}
