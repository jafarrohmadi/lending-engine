package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/pkg/logger"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/fx"
)

type OutboxRelayWorker interface {
	Start()
	Stop()
}

type outboxRelayWorkerImpl struct {
	outboxRepo repository.OutboxRepository
	conn       *amqp.Connection
	log        logger.ILogger
	cancel     context.CancelFunc
	// now is the clock used for retry times (nil means time.Now); tests set it.
	now func() time.Time
}

// brokerPublisher is the part of *amqp.Channel the relay uses, so batches can be tested without a
// broker.
type brokerPublisher interface {
	PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error
}

func (w *outboxRelayWorkerImpl) clock() time.Time {
	if w.now != nil {
		return w.now()
	}
	return time.Now()
}

func NewOutboxRelayWorker(
	lifecycle fx.Lifecycle,
	outboxRepo repository.OutboxRepository,
	conn *amqp.Connection,
	log logger.ILogger,
) OutboxRelayWorker {
	worker := &outboxRelayWorkerImpl{
		outboxRepo: outboxRepo,
		conn:       conn,
		log:        log,
	}

	lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			worker.Start()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			worker.Stop()
			return nil
		},
	})

	return worker
}

func (w *outboxRelayWorkerImpl) Start() {
	w.log.Info(context.Background(), "Starting Outbox Relay Worker")
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel = cancel

	go w.run(ctx)
}

func (w *outboxRelayWorkerImpl) Stop() {
	w.log.Info(context.Background(), "Stopping Outbox Relay Worker")
	if w.cancel != nil {
		w.cancel()
	}
}

func (w *outboxRelayWorkerImpl) run(ctx context.Context) {
	if w.conn == nil {
		w.log.Info(ctx, "RabbitMQ connection is nil, Outbox Relay worker is disabled")
		return
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	// Declare exchange if not exists
	ch, err := w.conn.Channel()
	if err != nil {
		w.log.Error(ctx, fmt.Sprintf("Outbox worker failed to open channel: %v", err))
		return
	}
	defer ch.Close()

	err = ch.ExchangeDeclare(
		"outbox.events", // name
		"topic",         // type
		true,            // durable
		false,           // auto-deleted
		false,           // internal
		false,           // no-wait
		nil,             // arguments
	)
	if err != nil {
		w.log.Error(ctx, fmt.Sprintf("Outbox worker failed to declare exchange: %v", err))
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.processBatch(ctx, ch)
		}
	}
}

const (
	brokerBatchSize   = 50
	brokerMaxAttempts = 10
	// A claim older than this belongs to a relay that died mid-batch and is taken over.
	brokerClaimTimeout = 5 * time.Minute

	brokerRetryBase = 30 * time.Second
	brokerRetryCap  = time.Hour
)

// brokerRetryDelay is how long to wait before publishing an event again after its attempts-th
// failure: 30s, 1m, 2m, 4m ... capped at one hour. A broker that is down for a while is not
// hammered every minute, and events are not given up on quickly.
func brokerRetryDelay(attempts int) time.Duration {
	if attempts < 1 {
		attempts = 1
	}
	delay := brokerRetryBase
	for i := 1; i < attempts; i++ {
		delay *= 2
		if delay >= brokerRetryCap {
			return brokerRetryCap
		}
	}
	return delay
}

func (w *outboxRelayWorkerImpl) processBatch(ctx context.Context, ch brokerPublisher) {
	events, err := w.outboxRepo.ClaimForBroker(ctx, brokerBatchSize, brokerMaxAttempts, brokerClaimTimeout)
	if err != nil {
		w.log.Error(ctx, fmt.Sprintf("Failed to claim pending outbox events: %v", err))
		return
	}
	if len(events) == 0 {
		return
	}

	w.log.Info(ctx, fmt.Sprintf("Publishing %d outbox events", len(events)))

	for _, event := range events {
		routingKey := fmt.Sprintf("%s.%s", event.AggregateType, event.EventType)

		msgBody, _ := json.Marshal(map[string]interface{}{
			"id":             event.ID,
			"aggregate_type": event.AggregateType,
			"aggregate_id":   event.AggregateID,
			"event_type":     event.EventType,
			"payload":        event.Payload,
			"created_at":     event.CreatedAt,
		})

		err := ch.PublishWithContext(
			ctx,
			"outbox.events", // exchange
			routingKey,      // routing key
			false,           // mandatory
			false,           // immediate
			amqp.Publishing{
				ContentType:  "application/json",
				DeliveryMode: amqp.Persistent,
				Body:         msgBody,
				MessageId:    event.ID, // stable across retries, so consumers can de-duplicate
			},
		)
		if err != nil {
			attempts := event.BrokerAttempts + 1
			if attempts >= brokerMaxAttempts {
				w.log.Error(ctx, fmt.Sprintf("Giving up publishing event %s after %d attempts: %v", event.ID, attempts, err))
			} else {
				w.log.Error(ctx, fmt.Sprintf("Failed to publish event %s (attempt %d): %v", event.ID, attempts, err))
			}
			if markErr := w.outboxRepo.MarkPublishFailed(ctx, event.ID, w.clock().Add(brokerRetryDelay(attempts)), err.Error()); markErr != nil {
				w.log.Error(ctx, fmt.Sprintf("Could not record the failed publish of event %s: %v", event.ID, markErr))
			}
			continue
		}
		if markErr := w.outboxRepo.MarkPublished(ctx, event.ID); markErr != nil {
			// Published but not recorded: it will be published again after the claim times out.
			// The message id is the same, so consumers can drop the duplicate.
			w.log.Error(ctx, fmt.Sprintf("Published event %s but could not record it: %v", event.ID, markErr))
		}
	}
}
