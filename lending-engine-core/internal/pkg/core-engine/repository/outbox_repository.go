package repository

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
)

type OutboxRepository interface {
	Create(ctx context.Context, event *OutboxEvent) error
	FetchPending(ctx context.Context, limit int) ([]OutboxEvent, error)
	MarkProcessed(ctx context.Context, id string) error
	MarkFailed(ctx context.Context, id string, nextRetryAt time.Time) error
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

func (r *outboxRepositoryImpl) FetchPending(ctx context.Context, limit int) ([]OutboxEvent, error) {
	query := `
		SELECT * FROM outbox_events 
		WHERE status = 'PENDING' OR (status = 'FAILED' AND next_retry_at <= NOW())
		ORDER BY created_at ASC 
		LIMIT $1 
		FOR UPDATE SKIP LOCKED
	`
	var events []OutboxEvent
	if err := sqlx.SelectContext(ctx, r.ext, &events, query, limit); err != nil {
		return nil, err
	}
	return events, nil
}

func (r *outboxRepositoryImpl) MarkProcessed(ctx context.Context, id string) error {
	query := `UPDATE outbox_events SET status = 'PROCESSED', updated_at = NOW() WHERE id = $1`
	_, err := r.ext.ExecContext(ctx, query, id)
	return err
}

func (r *outboxRepositoryImpl) MarkFailed(ctx context.Context, id string, nextRetryAt time.Time) error {
	query := `
		UPDATE outbox_events 
		SET status = 'FAILED', retry_count = retry_count + 1, next_retry_at = $2, updated_at = NOW() 
		WHERE id = $1
	`
	_, err := r.ext.ExecContext(ctx, query, id, nextRetryAt)
	return err
}
