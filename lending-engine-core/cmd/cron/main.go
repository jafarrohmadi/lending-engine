package main

import (
	"github.com/crediq/core/pkg/tenant"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/fx"

	"github.com/crediq/core/config"
	"github.com/crediq/core/internal/app/database"
	"github.com/crediq/core/internal/app/rabbitmq"
	core_engine "github.com/crediq/core/internal/pkg/core-engine"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/pkg/logger"
	amqp "github.com/rabbitmq/amqp091-go"
)

type EODMessage struct {
	CompanyID string    `json:"company_id"`
	AccountID string    `json:"account_id"`
	EODDate   time.Time `json:"eod_date"`
}

func runCron(
	shutdown fx.Shutdowner,
	txManager repository.TransactionManager,
	rabbitConn *amqp.Connection,
	log logger.ILogger,
) {
	ctx := context.Background()
	log.Info(ctx, "Starting EOD Cron Job...")

	// 1. Fetch active accounts
	accounts, err := txManager.ReadOnlyUOW().AccountRepo().ListActiveAccounts(tenant.WithSystemScope(ctx))
	if err != nil {
		log.Error(ctx, fmt.Sprintf("Failed to list active accounts: %v", err))
		shutdown.Shutdown()
		return
	}

	log.Info(ctx, fmt.Sprintf("Found %d active accounts for EOD processing", len(accounts)))

	// 2. Open channel
	if rabbitConn == nil {
		log.Error(ctx, "RabbitMQ connection is unavailable; cannot publish EOD jobs")
		shutdown.Shutdown()
		return
	}
	ch, err := rabbitConn.Channel()
	if err != nil {
		log.Error(ctx, fmt.Sprintf("Failed to open channel: %v", err))
		shutdown.Shutdown()
		return
	}
	defer ch.Close()

	// 3. Publish message for each account
	eodDate := time.Now().UTC()
	for _, acc := range accounts {
		msg := EODMessage{
			CompanyID: acc.CompanyID,
			AccountID: acc.ID,
			EODDate:   eodDate,
		}

		body, err := json.Marshal(msg)
		if err != nil {
			log.Error(ctx, fmt.Sprintf("Failed to marshal EOD message for account %s: %v", acc.ID, err))
			continue
		}

		err = ch.PublishWithContext(
			ctx,
			"",            // exchange
			"eod.process", // routing key
			false,         // mandatory
			false,         // immediate
			amqp.Publishing{
				ContentType: "application/json",
				Body:        body,
			},
		)
		if err != nil {
			log.Error(ctx, fmt.Sprintf("Failed to publish EOD message for account %s: %v", acc.ID, err))
		} else {
			log.Info(ctx, fmt.Sprintf("Published EOD job for account %s", acc.ID))
		}
	}

	log.Info(ctx, "EOD Cron Job completed successfully")
	shutdown.Shutdown()
}

func main() {
	app := fx.New(
		config.Module,
		logger.Module,
		database.Module,
		rabbitmq.Module,
		core_engine.CoreModule,
		fx.Invoke(runCron),
	)

	app.Run()
}
