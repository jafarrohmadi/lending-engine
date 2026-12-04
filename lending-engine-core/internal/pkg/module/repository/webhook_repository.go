package repository

import (
	"context"

	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/jmoiron/sqlx"
)

type WebhookRepository interface {
	Create(ctx context.Context, webhook *aggregate.WebhookEndpoint) error
	GetByID(ctx context.Context, id string) (*aggregate.WebhookEndpoint, error)
	ListByCompanyID(ctx context.Context, companyID string) ([]aggregate.WebhookEndpoint, error)
}

type webhookRepositoryImpl struct {
	ext sqlx.ExtContext
}

func NewWebhookRepository(ext sqlx.ExtContext) WebhookRepository {
	return &webhookRepositoryImpl{ext: ext}
}

func (r *webhookRepositoryImpl) Create(ctx context.Context, webhook *aggregate.WebhookEndpoint) error {
	query := `INSERT INTO webhook_endpoints (
		id, company_id, url, secret, events, is_active
	) VALUES (
		:id, :company_id, :url, :secret, :events, :is_active
	)`
	_, err := sqlx.NamedExecContext(ctx, r.ext, query, webhook)
	return err
}

func (r *webhookRepositoryImpl) GetByID(ctx context.Context, id string) (*aggregate.WebhookEndpoint, error) {
	query := `SELECT * FROM webhook_endpoints WHERE id = $1`
	var webhook aggregate.WebhookEndpoint
	if err := sqlx.GetContext(ctx, r.ext, &webhook, query, id); err != nil {
		return nil, err
	}
	return &webhook, nil
}

func (r *webhookRepositoryImpl) ListByCompanyID(ctx context.Context, companyID string) ([]aggregate.WebhookEndpoint, error) {
	query := `SELECT * FROM webhook_endpoints WHERE company_id = $1 AND is_active = true`
	var webhooks []aggregate.WebhookEndpoint
	if err := sqlx.SelectContext(ctx, r.ext, &webhooks, query, companyID); err != nil {
		return nil, err
	}
	return webhooks, nil
}
