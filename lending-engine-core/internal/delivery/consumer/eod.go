// Package consumer holds the message handlers run by cmd/consumer, kept out of main so they can be
// tested without a broker.
package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/crediq/core/pkg/contextdecorator"
	"github.com/crediq/core/pkg/logger"
)

// EODQueue is the queue cron publishes one message per account to; EODDeadLetterQueue receives
// the messages that could not be processed (declared in internal/app/rabbitmq).
const (
	EODQueue           = "eod.process"
	EODDeadLetterQueue = "eod.process.dlq"
	// FailureReasonHeader carries why a message was dead-lettered.
	FailureReasonHeader = "x-failure-reason"
)

// EODMessage is one account's end-of-day job.
type EODMessage struct {
	CompanyID string    `json:"company_id"`
	AccountID string    `json:"account_id"`
	EODDate   time.Time `json:"eod_date"`
}

// Acknowledger is the part of amqp.Delivery the handler uses.
type Acknowledger interface {
	Ack(multiple bool) error
	Nack(multiple, requeue bool) error
}

// DeadLetterFunc publishes a message body to the dead-letter queue with the failure reason.
type DeadLetterFunc func(ctx context.Context, body []byte, reason string) error

// HandleEODMessage runs EOD for one message. A message that is malformed or incomplete, or whose EOD
// fails, is published to the dead-letter queue with the reason and then acknowledged. If that
// publish fails the message is nacked without requeue, so the queue's dead-letter policy still keeps
// it. A message is acknowledged without a dead letter only when EOD succeeded. log may be nil.
func HandleEODMessage(ctx context.Context, body []byte, d Acknowledger, eod usecase.CalculateEODUsecase, deadLetter DeadLetterFunc, log logger.ILogger) {
	fail := func(reason string) {
		if log != nil {
			log.Error(ctx, "EOD message dead-lettered: "+reason)
		}
		if err := deadLetter(ctx, body, reason); err != nil {
			if log != nil {
				log.Error(ctx, fmt.Sprintf("could not publish to %s (%v); nacking so the queue dead-letters it", EODDeadLetterQueue, err))
			}
			_ = d.Nack(false, false)
			return
		}
		_ = d.Ack(false)
	}

	var msg EODMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		fail(fmt.Sprintf("invalid message: %v", err))
		return
	}
	switch {
	case msg.CompanyID == "":
		fail("invalid message: company_id is missing")
		return
	case msg.AccountID == "":
		fail("invalid message: account_id is missing")
		return
	case msg.EODDate.IsZero():
		fail("invalid message: eod_date is missing")
		return
	}

	accountCtx := contextdecorator.NewContextDecorator().SetCompanyIDCtx(ctx, msg.CompanyID)
	if err := eod.ExecuteForAccount(accountCtx, msg.AccountID, msg.EODDate); err != nil {
		fail(fmt.Sprintf("EOD failed for account %s on %s: %v", msg.AccountID, msg.EODDate.Format("2006-01-02"), err))
		return
	}
	if log != nil {
		log.Info(ctx, fmt.Sprintf("EOD completed for account %s on %s", msg.AccountID, msg.EODDate.Format("2006-01-02")))
	}
	_ = d.Ack(false)
}
