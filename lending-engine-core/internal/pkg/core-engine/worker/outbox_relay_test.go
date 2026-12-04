package worker

import (
	"context"
	"errors"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"

	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/internal/pkg/core-engine/repository/mocks"
)

type nopLogger struct{}

func (nopLogger) Info(context.Context, string, ...zap.Field)  {}
func (nopLogger) Error(context.Context, string, ...zap.Field) {}
func (nopLogger) Fatal(context.Context, string, ...zap.Field) {}

func TestBrokerRetryDelay_GrowsThenCaps(t *testing.T) {
	want := []time.Duration{
		30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute, 8 * time.Minute,
		16 * time.Minute, 32 * time.Minute, time.Hour, time.Hour, time.Hour,
	}
	for i, w := range want {
		if got := brokerRetryDelay(i + 1); got != w {
			t.Errorf("attempt %d: got %s, want %s", i+1, got, w)
		}
	}
	if brokerRetryDelay(0) != 30*time.Second || brokerRetryDelay(-3) != 30*time.Second {
		t.Error("a missing attempt count must behave like the first attempt")
	}
	if brokerRetryDelay(1000) != time.Hour {
		t.Error("a very large attempt count must stay at the cap")
	}
}

// fakePublisher fails the first `failures` publishes, then succeeds.
type fakePublisher struct {
	failures int
	calls    []amqp.Publishing
	keys     []string
}

func (p *fakePublisher) PublishWithContext(_ context.Context, exchange, key string, _, _ bool, msg amqp.Publishing) error {
	p.calls = append(p.calls, msg)
	p.keys = append(p.keys, exchange+" "+key)
	if len(p.calls) <= p.failures {
		return errors.New("broker unavailable")
	}
	return nil
}

// ledger-and-eod 6.3: with a fixed clock, a failed publish schedules the retry at now + backoff for
// that attempt; a later batch that succeeds marks the event published; the attempt that reaches the
// maximum is still recorded, after which ClaimForBroker no longer returns the row (see the
// TestOutbox_GivesUpAfterMaxAttempts integration test).
func TestProcessBatch_RetriesWithBackoffThenPublishes(t *testing.T) {
	now := time.Date(2027, 1, 14, 9, 0, 0, 0, time.UTC)
	event := repository.OutboxEvent{ID: "evt-1", AggregateType: "ACCOUNT", AggregateID: "acc-1", EventType: "LOAN_DISBURSED", Payload: `{"a":1}`}
	repo := &mocks.OutboxRepository{}
	w := &outboxRelayWorkerImpl{outboxRepo: repo, log: nopLogger{}, now: func() time.Time { return now }}
	pub := &fakePublisher{failures: 1}

	// Batch 1: first attempt fails -> retry 30s later.
	repo.On("ClaimForBroker", mock.Anything, brokerBatchSize, brokerMaxAttempts, brokerClaimTimeout).Return([]repository.OutboxEvent{event}, nil).Once()
	repo.On("MarkPublishFailed", mock.Anything, "evt-1", now.Add(30*time.Second), "broker unavailable").Return(nil).Once()
	w.processBatch(context.Background(), pub)

	// Batch 2: second attempt succeeds.
	event.BrokerAttempts = 1
	repo.On("ClaimForBroker", mock.Anything, brokerBatchSize, brokerMaxAttempts, brokerClaimTimeout).Return([]repository.OutboxEvent{event}, nil).Once()
	repo.On("MarkPublished", mock.Anything, "evt-1").Return(nil).Once()
	w.processBatch(context.Background(), pub)
	repo.AssertExpectations(t)

	if len(pub.calls) != 2 || pub.keys[1] != "outbox.events ACCOUNT.LOAN_DISBURSED" || pub.calls[1].MessageId != "evt-1" {
		t.Fatalf("publishes %v %+v; want two to outbox.events with routing key ACCOUNT.LOAN_DISBURSED and message id evt-1", pub.keys, pub.calls)
	}
}

func TestProcessBatch_LastAttemptIsRecorded(t *testing.T) {
	now := time.Date(2027, 1, 14, 9, 0, 0, 0, time.UTC)
	event := repository.OutboxEvent{ID: "evt-9", AggregateType: "ACCOUNT", EventType: "X", BrokerAttempts: brokerMaxAttempts - 1}
	repo := &mocks.OutboxRepository{}
	w := &outboxRelayWorkerImpl{outboxRepo: repo, log: nopLogger{}, now: func() time.Time { return now }}
	repo.On("ClaimForBroker", mock.Anything, brokerBatchSize, brokerMaxAttempts, brokerClaimTimeout).Return([]repository.OutboxEvent{event}, nil).Once()
	repo.On("MarkPublishFailed", mock.Anything, "evt-9", now.Add(time.Hour), "broker unavailable").Return(nil).Once()
	w.processBatch(context.Background(), &fakePublisher{failures: 100})
	repo.AssertExpectations(t)
}
