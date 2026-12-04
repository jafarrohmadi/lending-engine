package usecase

import (
	"github.com/crediq/core/pkg/safeurl"
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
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

	webhookRetryBase = time.Minute
	webhookRetryCap  = time.Hour
)

// webhookRetryDelay is the wait before the next delivery attempt after retryCount failures:
// 1m, 2m, 4m ... capped at one hour. The old 2^n minutes had no cap and overflowed
// time.Duration after about 27 failures. The sender stops after repository.WebhookMaxAttempts.
func webhookRetryDelay(retryCount int) time.Duration {
	delay := webhookRetryBase
	for i := 1; i < retryCount; i++ {
		delay *= 2
		if delay >= webhookRetryCap {
			return webhookRetryCap
		}
	}
	return delay
}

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
				event.NextRetryAt = time.Now().Add(webhookRetryDelay(event.RetryCount))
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

		// Filter to active endpoints subscribed to this event type (empty Events = all).
		var matched []aggregate.WebhookEndpoint
		for _, ep := range endpoints {
			if !ep.IsActive {
				continue
			}
			if !endpointSubscribes(ep.Events, event.EventType) {
				continue
			}
			matched = append(matched, ep)
		}

		if len(matched) == 0 {
			_ = u.txManager.ExecuteInTx(ctx, func(txUow repository.UnitOfWork) error {
				event.Status = repository.OutboxStatusProcessed
				return txUow.OutboxRepo().UpdateEvent(ctx, &event)
			})
			continue
		}

		successCount := 0
		var logs []*entity.WebhookDeliveryLog

		for _, ep := range matched {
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
			// Delivery is at least once (a row left in PROCESSING by a crashed sender is sent
			// again), so receivers need a stable id to drop repeats.
			req.Header.Set("X-Webhook-Event-Id", event.ID)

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

			respBodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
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

			if successCount == len(matched) {
				event.Status = repository.OutboxStatusProcessed
			} else {
				event.RetryCount++
				event.NextRetryAt = time.Now().Add(webhookRetryDelay(event.RetryCount))
				event.Status = repository.OutboxStatusFailed
			}

			return txUow.OutboxRepo().UpdateEvent(ctx, &event)
		})
	}

	return nil
}

// endpointSubscribes reports whether a webhook endpoint's configured events filter matches eventType.
// Empty, "[]", or "*" subscribes to all events; otherwise JSON array or comma-separated event names are matched.
func endpointSubscribes(eventsRaw, eventType string) bool {
	trimmed := strings.TrimSpace(eventsRaw)
	if trimmed == "" || trimmed == "*" || trimmed == "[]" {
		return true
	}
	var list []string
	if err := json.Unmarshal([]byte(trimmed), &list); err == nil {
		if len(list) == 0 {
			return true
		}
		for _, ev := range list {
			if ev == "*" || ev == eventType {
				return true
			}
		}
		return false
	}
	for _, ev := range strings.Split(trimmed, ",") {
		ev = strings.TrimSpace(ev)
		if ev == "*" || ev == eventType {
			return true
		}
	}
	return false
}
