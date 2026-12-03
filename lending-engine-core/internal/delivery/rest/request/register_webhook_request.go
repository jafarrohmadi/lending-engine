package request

type RegisterWebhookRequest struct {
	CompanyID string   `json:"-"`
	URL       string   `json:"url" validate:"required,url"`
	Events    []string `json:"events" validate:"required"`
}
