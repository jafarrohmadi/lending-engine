package main

import (
	"github.com/crediq/core/pkg/contextdecorator"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/fx"

	"github.com/crediq/core/config"
	"github.com/crediq/core/internal/app/database"
	"github.com/crediq/core/internal/app/rabbitmq"
	core_engine "github.com/crediq/core/internal/pkg/core-engine"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/crediq/core/internal/pkg/module"
	moduleUsecase "github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/crediq/core/pkg/logger"
	amqp "github.com/rabbitmq/amqp091-go"
)

type EODMessage struct {
	CompanyID string    `json:"company_id"`
	AccountID string    `json:"account_id"`
	EODDate   time.Time `json:"eod_date"`
}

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
				"eod.process", // queue
				"",            // consumer
				false,         // auto-ack (manual ack)
				false,         // exclusive
				false,         // no-local
				false,         // no-wait
				nil,           // args
			)
			if err != nil {
				return fmt.Errorf("failed to start consuming: %w", err)
			}

			log.Info(ctx, "EOD Consumer started, waiting for messages...")

			go func() {
				// We need a persistent background context for processing messages
				bgCtx := context.Background()
				for msg := range msgs {
					var eodMsg EODMessage
					if err := json.Unmarshal(msg.Body, &eodMsg); err != nil {
						log.Error(bgCtx, fmt.Sprintf("Failed to unmarshal message: %v. Rejecting.", err))
						msg.Reject(false) // Send to DLQ, do not requeue invalid json
						continue
					}

					log.Info(bgCtx, fmt.Sprintf("Processing EOD for Account ID: %s, Date: %s", eodMsg.AccountID, eodMsg.EODDate))

					// Run EOD calculation inside the usecase for a single account
					if eodMsg.CompanyID == "" {
						log.Error(bgCtx, fmt.Sprintf("EOD message for Account ID %s has no company_id. Rejecting.", eodMsg.AccountID))
						msg.Reject(false)
						continue
					}
					accountCtx := contextdecorator.NewContextDecorator().SetCompanyIDCtx(bgCtx, eodMsg.CompanyID)
					err := eodUsecase.ExecuteForAccount(accountCtx, eodMsg.AccountID, eodMsg.EODDate)
					if err != nil {
						log.Error(bgCtx, fmt.Sprintf("EOD process failed for Account ID: %s. Error: %v. Nacking to DLQ.", eodMsg.AccountID, err))
						// Nack with requeue=false so it goes to dead-letter queue (DLQ)
						msg.Nack(false, false)
					} else {
						log.Info(bgCtx, fmt.Sprintf("Successfully completed EOD for Account ID: %s", eodMsg.AccountID))
						msg.Ack(false)
					}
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
		core_engine.Module,
		module.Module,
		fx.Invoke(startConsumer),
	)

	app.Run()
}
