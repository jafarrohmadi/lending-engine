package main

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/fx"

	"github.com/crediq/core/config"
	"github.com/crediq/core/internal/app/database"
	"github.com/crediq/core/internal/app/rabbitmq"
	"github.com/crediq/core/internal/delivery/consumer"
	core_engine "github.com/crediq/core/internal/pkg/core-engine"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/crediq/core/internal/pkg/module"
	moduleUsecase "github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/crediq/core/pkg/logger"
	amqp "github.com/rabbitmq/amqp091-go"
)

func startConsumer(
	lifecycle fx.Lifecycle,
	eodUsecase usecase.CalculateEODUsecase,
	outboxUsecase moduleUsecase.ProcessOutboxUsecase,
	rabbitConn *amqp.Connection,
	log logger.ILogger,
) {
	var ch *amqp.Channel
	stopOutbox := make(chan struct{})

	lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if rabbitConn == nil {
				return fmt.Errorf("RabbitMQ connection is unavailable; cannot start EOD consumer")
			}
			var err error
			ch, err = rabbitConn.Channel()
			if err != nil {
				return fmt.Errorf("failed to open channel: %w", err)
			}

			// Prefetch 1 message at a time to distribute load among multiple consumers
			err = ch.Qos(1, 0, false)
			if err != nil {
				return fmt.Errorf("failed to set Qos: %w", err)
			}

			msgs, err := ch.Consume(
				consumer.EODQueue, // queue
				"",                // consumer
				false,             // auto-ack (manual ack)
				false,             // exclusive
				false,             // no-local
				false,             // no-wait
				nil,               // args
			)
			if err != nil {
				return fmt.Errorf("failed to start consuming: %w", err)
			}

			log.Info(ctx, "EOD Consumer started, waiting for messages...")

			go func() {
				// We need a persistent background context for processing messages
				bgCtx := context.Background()
				for msg := range msgs {
					delivery := msg
					// Failed messages go to the DLQ with the reason in a header (consumer.HandleEODMessage).
					deadLetter := func(ctx context.Context, body []byte, reason string) error {
						headers := amqp.Table{consumer.FailureReasonHeader: reason, "x-original-queue": consumer.EODQueue}
						for k, v := range delivery.Headers {
							if _, set := headers[k]; !set {
								headers[k] = v
							}
						}
						return ch.PublishWithContext(ctx, "", consumer.EODDeadLetterQueue, false, false, amqp.Publishing{
							ContentType:  delivery.ContentType,
							DeliveryMode: amqp.Persistent,
							MessageId:    delivery.MessageId,
							Headers:      headers,
							Body:         body,
						})
					}
					consumer.HandleEODMessage(bgCtx, delivery.Body, delivery, eodUsecase, deadLetter, log)
				}
			}()

			// Start background OutboxWorker loop running every 10 seconds
			log.Info(ctx, "Starting background Webhook OutboxWorker (runs every 10s)...")
			ticker := time.NewTicker(10 * time.Second)
			go func() {
				bgCtx := context.Background()
				for {
					select {
					case <-ticker.C:
						if err := outboxUsecase.Execute(bgCtx); err != nil {
							log.Error(bgCtx, fmt.Sprintf("Outbox worker execution failed: %v", err))
						}
					case <-stopOutbox:
						ticker.Stop()
						return
					}
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			close(stopOutbox)
			if ch != nil {
				log.Info(ctx, "Closing consumer channel")
				return ch.Close()
			}
			return nil
		},
	})
}

func main() {
	app := fx.New(
		config.Module,
		logger.Module,
		database.Module,
		rabbitmq.Module,
		core_engine.CoreModule,
		module.CoreModule,
		fx.Invoke(startConsumer),
	)

	app.Run()
}
