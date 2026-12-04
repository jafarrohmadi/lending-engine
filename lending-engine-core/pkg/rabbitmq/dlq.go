package rabbitmq

import (
	"fmt"

	"context"
	"github.com/crediq/core/pkg/logger"
	amqp "github.com/rabbitmq/amqp091-go"
)

type BaseRabbitMQDLQ interface {
	InitQueue(exchangeName, routingKey, queueName string, durable, autoDelete bool, messageTTL int) (amqp.Queue, error)
}

type baseRabbitMQDLQ struct {
	conn *amqp.Connection
	log  logger.ILogger
}

func NewBaseRabbitMQDLQ(conn *amqp.Connection, log logger.ILogger) BaseRabbitMQDLQ {
	return &baseRabbitMQDLQ{
		conn: conn,
		log:  log,
	}
}

// InitQueue : Declare and binding queue,  queue name will be combination of is q.ServiceCode.routingKey
func (b *baseRabbitMQDLQ) InitQueue(exchangeName, routingKey, queueName string, durable, autoDelete bool, messageTTL int) (amqp.Queue, error) {
	var err error
	var queue amqp.Queue

	dlqName := queueName + ".dlq"
	if _, err = b.declareQueue(dlqName, durable, autoDelete, nil); err != nil {
		b.log.Error(context.Background(), fmt.Sprintf("failed declaring dlq: %v", err))
		return amqp.Queue{}, err
	}

	queueArgs := amqp.Table{
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": dlqName,
		"x-message-ttl":             int32(messageTTL), // Time in milliseconds before unacknowledged messages are sent to the DLQ
	}

	if queue, err = b.declareQueue(queueName, durable, autoDelete, queueArgs); err != nil {
		b.log.Error(context.Background(), fmt.Sprintf("failed declaring queue: %v", err))
	} else {
		if err = b.bindQueue(queue, exchangeName, routingKey, queueArgs); err != nil {
			b.log.Error(context.Background(), fmt.Sprintf("failed binding queue: %v", err))
		}
	}

	return queue, err
}

func (b *baseRabbitMQDLQ) declareQueue(name string, durable, autoDelete bool, args amqp.Table) (amqp.Queue, error) {
	ch, err := b.conn.Channel()
	if err != nil {
		return amqp.Queue{}, err
	}
	defer ch.Close()

	q, err := ch.QueueDeclare(
		name,       // name
		durable,    // durable
		autoDelete, // delete when unused
		false,      // exclusive
		false,      // no-wait
		args,       // arguments
	)
	if err != nil {
		b.log.Error(context.Background(), fmt.Sprintf("error on declare queue: %v", err))
	}
	return q, err
}

func (b *baseRabbitMQDLQ) bindQueue(q amqp.Queue, exchangeName, routingKey string, args amqp.Table) error {
	ch, err := b.conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	err = ch.QueueBind(
		q.Name,       // queue name
		routingKey,   // routing key
		exchangeName, // exchange
		false,
		args,
	)
	if err != nil {
		b.log.Error(context.Background(), fmt.Sprintf("error on bind queue: %v", err))
	}
	return err
}
