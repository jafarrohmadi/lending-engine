package usecase

import (
	"github.com/crediq/core/pkg/safeurl"
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"

	"github.com/crediq/core/internal/pkg/module/domain/entity"
	"github.com/crediq/core/internal/pkg/module/repository"
	"github.com/oklog/ulid/v2"
)

type ProcessOutboxUsecase interface {
	Execute(ctx context.Context) error
}

type processOutboxUsecaseImpl struct {
	txManager  repository.TransactionManager
	httpClient *http.Client
}

const (
	outboxHTTPTimeout = 10 * time.Second
	outboxBatchSize   = 10
)

func NewProcessOutboxUsecase(tm repository.TransactionManager) ProcessOutboxUsecase {
	return &processOutboxUsecaseImpl{
		txManager: tm,
		// Refuses to connect to internal addresses and does not follow redirects.
		httpClient: safeurl.NewHTTPClient(outboxHTTPTimeout),
	}
}

func (u *processOutboxUsecaseImpl) Execute(ctx context.Context) error {
	var events []repository.OutboxEvent

	// Step 1: Fetch and lock pending events, transitioning them to PROCESSING to release locks immediately.
	err := u.txManager.ExecuteInTx(ctx, func(txUow repository.UnitOfWork) error {
		fetched, err := txUow.OutboxRepo().ListPendingEvents(ctx, outboxBatchSize)
		if err != nil {
			return err
		}

		for _, event := range fetched {
			event.Status = repository.OutboxStatusProcessing
			if err := txUow.OutboxRepo().UpdateEvent(ctx, &event); err != nil {
				return err
			}
			events = append(events, event)
		}
		return nil
	})

	if err != nil {
		return fmt.Errorf("failed to fetch and lock pending events: %w", err)
	}

	if len(events) == 0 {
		return nil
	}

	uow := u.txManager.ReadOnlyUOW()

	// Step 2: Process webhook dispatches outside transaction locks.
	for _, event := range events {
		endpoints, err := uow.WebhookRepo().ListByCompanyID(ctx, event.CompanyID)
		if err != nil {
			// If we fail to list endpoints, mark the event as failed.
			_ = u.txManager.ExecuteInTx(ctx, func(txUow repository.UnitOfWork) error {
				event.Status = repository.OutboxStatusFailed
				event.RetryCount++
				event.NextRetryAt = time.Now().Add(5 * time.Minute)
				return txUow.OutboxRepo().UpdateEvent(ctx, &event)
			})
			continue
		}

		if len(endpoints) == 0 {
			// No endpoints to deliver to. Mark processed directly.
			_ = u.txManager.ExecuteInTx(ctx, func(txUow repository.UnitOfWork) error {
				event.Status = repository.OutboxStatusProcessed
				return txUow.OutboxRepo().UpdateEvent(ctx, &event)
			})
			continue
		}

		successCount := 0
		var logs []*entity.WebhookDeliveryLog

		for _, ep := range endpoints {
			mac := hmac.New(sha256.New, []byte(ep.Secret))
			mac.Write([]byte(event.Payload))
			sig := hex.EncodeToString(mac.Sum(nil))

			req, err := http.NewRequestWithContext(ctx, "POST", ep.URL, bytes.NewBufferString(event.Payload))
			if err != nil {
				logs = append(logs, &entity.WebhookDeliveryLog{
					ID:                ulid.Make().String(),
					WebhookEndpointID: ep.ID,
					OutboxEventID:     event.ID,
					HTTPStatusCode:    0,
					RequestPayload:    event.Payload,
					ResponseBody:      "",
					ErrorMessage:      err.Error(),
					CreatedAt:         time.Now(),
				})
				continue
			}

			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Webhook-Signature", sig)
			req.Header.Set("X-Webhook-Event", event.EventType)

			resp, err := u.httpClient.Do(req)
			if err != nil {
				logs = append(logs, &entity.WebhookDeliveryLog{
					ID:                ulid.Make().String(),
					WebhookEndpointID: ep.ID,
					OutboxEventID:     event.ID,
					HTTPStatusCode:    0,
					RequestPayload:    event.Payload,
					ResponseBody:      "",
					ErrorMessage:      err.Error(),
					CreatedAt:         time.Now(),
				})
				continue
			}

			respBodyBytes, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			respBody := string(respBodyBytes)

			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				successCount++
				logs = append(logs, &entity.WebhookDeliveryLog{
					ID:                ulid.Make().String(),
					WebhookEndpointID: ep.ID,
					OutboxEventID:     event.ID,
					HTTPStatusCode:    resp.StatusCode,
					RequestPayload:    event.Payload,
					ResponseBody:      respBody,
					CreatedAt:         time.Now(),
				})
			} else {
				logs = append(logs, &entity.WebhookDeliveryLog{
					ID:                ulid.Make().String(),
					WebhookEndpointID: ep.ID,
					OutboxEventID:     event.ID,
					HTTPStatusCode:    resp.StatusCode,
					RequestPayload:    event.Payload,
					ResponseBody:      respBody,
					ErrorMessage:      fmt.Sprintf("HTTP %d received", resp.StatusCode),
					CreatedAt:         time.Now(),
				})
			}
		}

		// Step 3: Record logs and update the final outbox event status in a transaction.
		_ = u.txManager.ExecuteInTx(ctx, func(txUow repository.UnitOfWork) error {
			for _, log := range logs {
				_ = txUow.OutboxRepo().CreateDeliveryLog(ctx, log)
			}

			if successCount > 0 {
				event.Status = repository.OutboxStatusProcessed
			} else {
				event.RetryCount++
				backoffMins := int(math.Pow(2, float64(event.RetryCount)))
				event.NextRetryAt = time.Now().Add(time.Duration(backoffMins) * time.Minute)
				event.Status = repository.OutboxStatusFailed
			}

			return txUow.OutboxRepo().UpdateEvent(ctx, &event)
		})
	}

	return nil
}
