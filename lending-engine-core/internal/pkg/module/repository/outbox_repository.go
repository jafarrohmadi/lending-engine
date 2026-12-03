package repository

import (
	"context"

	"github.com/crediq/core/internal/pkg/module/domain/entity"
	"github.com/jmoiron/sqlx"
)

type OutboxRepository interface {
	ListPendingEvents(ctx context.Context, limit int) ([]OutboxEvent, error)
	UpdateEvent(ctx context.Context, event *OutboxEvent) error
	CreateDeliveryLog(ctx context.Context, log *entity.WebhookDeliveryLog) error
}

type outboxRepositoryImpl struct {
	ext sqlx.ExtContext
}

func NewOutboxRepository(ext sqlx.ExtContext) OutboxRepository {
	return &outboxRepositoryImpl{ext: ext}
}

func (r *outboxRepositoryImpl) ListPendingEvents(ctx context.Context, limit int) ([]OutboxEvent, error) {
	query := `SELECT * FROM outbox_events 
	          WHERE status = 'PENDING' OR (status = 'FAILED' AND (next_retry_at IS NULL OR next_retry_at <= NOW()))
	          ORDER BY created_at ASC 
	          LIMIT $1
	          FOR UPDATE SKIP LOCKED`
	var events []OutboxEvent
	if err := sqlx.SelectContext(ctx, r.ext, &events, query, limit); err != nil {
		return nil, err
	}
	return events, nil
}

func (r *outboxRepositoryImpl) UpdateEvent(ctx context.Context, event *OutboxEvent) error {
	query := `UPDATE outbox_events SET 
	              status = :status, 
	              retry_count = :retry_count, 
	              next_retry_at = :next_retry_at, 
	              updated_at = NOW() 
	          WHERE id = :id`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, event)
	return err
}

func (r *outboxRepositoryImpl) CreateDeliveryLog(ctx context.Context, log *entity.WebhookDeliveryLog) error {
	query := `INSERT INTO webhook_delivery_logs (
	              id, webhook_endpoint_id, outbox_event_id, http_status_code, request_payload, response_body, error_message, created_at
	          ) VALUES (
	              :id, :webhook_endpoint_id, :outbox_event_id, :http_status_code, :request_payload, :response_body, :error_message, :created_at
	          )`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, log)
	return err
}
