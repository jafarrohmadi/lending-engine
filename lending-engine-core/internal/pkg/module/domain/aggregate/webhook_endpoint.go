package aggregate

import "github.com/oklog/ulid/v2"

type WebhookEndpoint struct {
	ID        string `db:"id" json:"id"`
	CompanyID string `db:"company_id" json:"company_id"`
	URL       string `db:"url" json:"url"`
	Secret    string `db:"secret" json:"secret"`
	Events    string `db:"events" json:"events"` // JSON string
	IsActive  bool   `db:"is_active" json:"is_active"`
}

func (WebhookEndpoint) TableName() string {
	return "webhook_endpoints"
}

func BuildWebhookEndpoint(companyID, url, secret, events string) *WebhookEndpoint {
	return &WebhookEndpoint{
		ID:        ulid.Make().String(),
		CompanyID: companyID,
		URL:       url,
		Secret:    secret,
		Events:    events,
		IsActive:  true,
	}
}
