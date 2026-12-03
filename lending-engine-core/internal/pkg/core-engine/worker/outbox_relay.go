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

func (w *outboxRelayWorkerImpl) processBatch(ctx context.Context, ch *amqp.Channel) {
	// Fetch up to 50 pending events using FOR UPDATE SKIP LOCKED
	events, err := w.outboxRepo.FetchPending(ctx, 50)
	if err != nil {
		w.log.Error(ctx, fmt.Sprintf("Failed to fetch pending outbox events: %v", err))
		return
	}

	if len(events) == 0 {
		return
	}

	w.log.Info(ctx, fmt.Sprintf("Processing %d outbox events", len(events)))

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
				MessageId:    event.ID,
			},
		)

		if err != nil {
			w.log.Error(ctx, fmt.Sprintf("Failed to publish event %s: %v", event.ID, err))
			// Mark failed and set next retry (e.g. exponential backoff, simplified to +1 minute here)
			nextRetry := time.Now().Add(1 * time.Minute)
			_ = w.outboxRepo.MarkFailed(ctx, event.ID, nextRetry)
		} else {
			_ = w.outboxRepo.MarkProcessed(ctx, event.ID)
		}
	}
}
