package repository

import (
	"time"

	"github.com/oklog/ulid/v2"
)

type OutboxEvent struct {
	ID            string              `db:"id" json:"id"`
	CompanyID     string              `db:"company_id" json:"company_id"`
	AggregateType OutboxAggregateType `db:"aggregate_type" json:"aggregate_type"`
	AggregateID   string              `db:"aggregate_id" json:"aggregate_id"`
	EventType     OutboxEventType     `db:"event_type" json:"event_type"`
	Payload       string              `db:"payload" json:"payload"` // JSON string
	Status        OutboxStatus        `db:"status" json:"status"`
	RetryCount    int                 `db:"retry_count" json:"retry_count"`
	NextRetryAt   time.Time           `db:"next_retry_at" json:"next_retry_at"`
	CreatedAt     time.Time           `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time           `db:"updated_at" json:"updated_at"`

	// State of delivery to the message broker, kept apart from Status (which the webhook sender
	// owns) so the two consumers of this table never hide events from each other.
	BrokerPublishedAt *time.Time `db:"broker_published_at" json:"broker_published_at,omitempty"`
	BrokerClaimedAt   *time.Time `db:"broker_claimed_at" json:"broker_claimed_at,omitempty"`
	BrokerAttempts    int        `db:"broker_attempts" json:"broker_attempts"`
	BrokerNextRetryAt *time.Time `db:"broker_next_retry_at" json:"broker_next_retry_at,omitempty"`
	BrokerLastError   *string    `db:"broker_last_error" json:"broker_last_error,omitempty"`
}

func (OutboxEvent) TableName() string {
	return "outbox_events"
}

func BuildOutboxEvent(
	companyID string,
	aggregateType OutboxAggregateType,
	aggregateID string,
	eventType OutboxEventType,
	payload string,
) *OutboxEvent {
	return &OutboxEvent{
		ID:            ulid.Make().String(),
		CompanyID:     companyID,
		AggregateType: aggregateType,
		AggregateID:   aggregateID,
		EventType:     eventType,
		Payload:       payload,
		Status:        OutboxStatusPending,
		RetryCount:    0,
		NextRetryAt:   time.Now(),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
}
