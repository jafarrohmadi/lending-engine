package entity

import (
	"time"
)

type WebhookDeliveryLog struct {
	ID                string    `db:"id" json:"id"`
	WebhookEndpointID string    `db:"webhook_endpoint_id" json:"webhook_endpoint_id"`
	OutboxEventID     string    `db:"outbox_event_id" json:"outbox_event_id"`
	HTTPStatusCode    int       `db:"http_status_code" json:"http_status_code"`
	RequestPayload    string    `db:"request_payload" json:"request_payload"` // JSON string
	ResponseBody      string    `db:"response_body" json:"response_body"`
	ErrorMessage      string    `db:"error_message" json:"error_message"`
	CreatedAt         time.Time `db:"created_at" json:"created_at"`
}

func (WebhookDeliveryLog) TableName() string {
	return "webhook_delivery_logs"
}
