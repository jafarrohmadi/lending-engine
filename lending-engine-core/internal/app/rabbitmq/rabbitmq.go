package rabbitmq

import (
	"context"
	"fmt"

	"github.com/crediq/core/config"
	"github.com/crediq/core/pkg/logger"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(NewRabbitMQConnection),
)

func NewRabbitMQConnection(lifecycle fx.Lifecycle, cfg *config.AppConfig, log logger.ILogger) (*amqp.Connection, error) {
	if cfg.RabbitMQ.URL == "" || cfg.RabbitMQ.URL == "disabled" {
		log.Info(context.Background(), "RabbitMQ is disabled in config, skipping connection")
		return nil, nil
	}

	conn, err := amqp.Dial(cfg.RabbitMQ.URL)
	if err != nil {
		log.Info(context.Background(), fmt.Sprintf("RabbitMQ not reachable (%v), continuing without RabbitMQ", err))
		return nil, nil
	}

	lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info(ctx, "Connected to RabbitMQ")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info(ctx, "Closing RabbitMQ connection")
			return conn.Close()
		},
	})

	// Declare queues
	ch, err := conn.Channel()
	if err != nil {
		log.Info(context.Background(), fmt.Sprintf("Failed to open RabbitMQ channel: %v", err))
		return conn, nil
	}
	defer ch.Close()

	// Declare EOD DLQ
	_, _ = ch.QueueDeclare(
		"eod.process.dlq", // name
		true,              // durable
		false,             // delete when unused
		false,             // exclusive
		false,             // no-wait
		nil,               // arguments
	)

	// Declare EOD main queue with DLQ argument
	args := amqp.Table{
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": "eod.process.dlq",
	}
	_, _ = ch.QueueDeclare(
		"eod.process", // name
		true,          // durable
		false,         // delete when unused
		false,         // exclusive
		false,         // no-wait
		args,          // arguments
	)

	return conn, nil
}
