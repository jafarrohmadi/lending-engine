package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/crediq/core/internal/pkg/module/application/command"
	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/crediq/core/internal/pkg/module/repository"
)

type RegisterWebhookUsecase interface {
	Execute(ctx context.Context, cmd command.RegisterWebhookCommand) (*aggregate.WebhookEndpoint, []string, error)
}

type registerWebhookUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewRegisterWebhookUsecase(tm repository.TransactionManager) RegisterWebhookUsecase {
	return &registerWebhookUsecaseImpl{
		txManager: tm,
	}
}

func (u *registerWebhookUsecaseImpl) Execute(ctx context.Context, cmd command.RegisterWebhookCommand) (*aggregate.WebhookEndpoint, []string, error) {
	eventsJSON, _ := json.Marshal(cmd.Events)

	// Generate random secret
	secretBytes := make([]byte, 32)
	_, _ = rand.Read(secretBytes)
	secret := hex.EncodeToString(secretBytes)

	webhook := aggregate.BuildWebhookEndpoint(
		cmd.CompanyID,
		cmd.URL,
		secret,
		string(eventsJSON),
	)
	err := u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		return uow.WebhookRepo().Create(ctx, webhook)
	})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to register webhook: %w", err)
	}

	var eventsList []string
	_ = json.Unmarshal([]byte(webhook.Events), &eventsList)

	return webhook, eventsList, nil
}
