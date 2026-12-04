package repository

import (
	"context"
	"sort"
	"time"

	"github.com/jmoiron/sqlx"
)

type OutboxRepository interface {
	Create(ctx context.Context, event *OutboxEvent) error
	// ClaimForBroker atomically takes up to limit events that still have to be published to the
	// message broker and marks them as claimed, so two relays never publish the same row. Events
	// whose earlier claim is older than staleAfter (a relay that died mid-batch) are taken again.
	// Events that already failed maxAttempts times are left alone.
	ClaimForBroker(ctx context.Context, limit, maxAttempts int, staleAfter time.Duration) ([]OutboxEvent, error)
	MarkPublished(ctx context.Context, id string) error
	// MarkPublishFailed records a failed publish and when to try again.
	MarkPublishFailed(ctx context.Context, id string, nextRetryAt time.Time, errMsg string) error
}

type outboxRepositoryImpl struct {
	ext sqlx.ExtContext
	// DB connection
}

func NewOutboxRepository(ext sqlx.ExtContext) OutboxRepository {
	return &outboxRepositoryImpl{ext: ext}
}

func (r *outboxRepositoryImpl) Create(ctx context.Context, event *OutboxEvent) error {
	query := `INSERT INTO outbox_events (
		id, company_id, aggregate_type, aggregate_id, event_type, payload,
		status, retry_count, next_retry_at, created_at, updated_at
	) VALUES (
		:id, :company_id, :aggregate_type, :aggregate_id, :event_type, :payload,
		:status, :retry_count, :next_retry_at, :created_at, :updated_at
	)`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, event)
	return err
}

func (r *outboxRepositoryImpl) ClaimForBroker(ctx context.Context, limit, maxAttempts int, staleAfter time.Duration) ([]OutboxEvent, error) {
	// One statement claims and returns the rows. SKIP LOCKED lets concurrent relays pick
	// different rows; the claim stamp keeps a row taken after this statement has committed.
	query := `
		UPDATE outbox_events SET broker_claimed_at = NOW()
		WHERE id IN (
			SELECT id FROM outbox_events
			WHERE broker_published_at IS NULL
			  AND broker_attempts < $2
			  AND (broker_next_retry_at IS NULL OR broker_next_retry_at <= NOW())
			  AND (broker_claimed_at IS NULL OR broker_claimed_at < NOW() - ($3 * interval '1 second'))
			ORDER BY created_at ASC
			LIMIT $1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING *`
	var events []OutboxEvent
	if err := sqlx.SelectContext(ctx, r.ext, &events, query, limit, maxAttempts, staleAfter.Seconds()); err != nil {
		return nil, err
	}
	sort.Slice(events, func(i, j int) bool { return events[i].CreatedAt.Before(events[j].CreatedAt) })
	return events, nil
}

func (r *outboxRepositoryImpl) MarkPublished(ctx context.Context, id string) error {
	_, err := r.ext.ExecContext(ctx, `
		UPDATE outbox_events
		SET broker_published_at = NOW(), broker_claimed_at = NULL, broker_last_error = NULL
		WHERE id = $1`, id)
	return err
}

func (r *outboxRepositoryImpl) MarkPublishFailed(ctx context.Context, id string, nextRetryAt time.Time, errMsg string) error {
	_, err := r.ext.ExecContext(ctx, `
		UPDATE outbox_events
		SET broker_attempts = broker_attempts + 1, broker_next_retry_at = $2, broker_claimed_at = NULL, broker_last_error = $3
		WHERE id = $1`, id, nextRetryAt, errMsg)
	return err
}
