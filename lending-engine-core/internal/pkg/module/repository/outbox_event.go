package repository

import (
	"time"
)

type OutboxEvent struct {
	ID            string        `db:"id" json:"id"`
	CompanyID     string        `db:"company_id" json:"company_id"`
	AggregateType AggregateType `db:"aggregate_type" json:"aggregate_type"`
	AggregateID   string        `db:"aggregate_id" json:"aggregate_id"`
	EventType     string        `db:"event_type" json:"event_type"`
	Payload       string        `db:"payload" json:"payload"` // JSON string
	Status        OutboxStatus  `db:"status" json:"status"`
	RetryCount    int           `db:"retry_count" json:"retry_count"`
	NextRetryAt   time.Time     `db:"next_retry_at" json:"next_retry_at"`
	CreatedAt     time.Time     `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time     `db:"updated_at" json:"updated_at"`

	// Delivery state of the message-broker relay. The webhook sender does not use it, but the table
	// has these columns and SELECT * must be able to read them.
	BrokerPublishedAt *time.Time `db:"broker_published_at" json:"-"`
	BrokerClaimedAt   *time.Time `db:"broker_claimed_at" json:"-"`
	BrokerAttempts    int        `db:"broker_attempts" json:"-"`
	BrokerNextRetryAt *time.Time `db:"broker_next_retry_at" json:"-"`
	BrokerLastError   *string    `db:"broker_last_error" json:"-"`
}

func (OutboxEvent) TableName() string {
	return "outbox_events"
}
