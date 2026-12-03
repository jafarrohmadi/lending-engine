package response

import (
	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
)

type WebhookResponse struct {
	ID        string   `json:"id"`
	CompanyID string   `json:"company_id"`
	URL       string   `json:"url"`
	Events    []string `json:"events"`
	IsActive  bool     `json:"is_active"`
}

func BuildWebhookResponse(w *aggregate.WebhookEndpoint, eventsList []string) *WebhookResponse {
	return &WebhookResponse{
		ID:        w.ID,
		CompanyID: w.CompanyID,
		URL:       w.URL,
		Events:    eventsList,
		IsActive:  w.IsActive,
	}
}
