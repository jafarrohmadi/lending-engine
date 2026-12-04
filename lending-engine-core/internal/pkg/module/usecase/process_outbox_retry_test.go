package usecase_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/crediq/core/internal/pkg/module/repository"
	"github.com/crediq/core/internal/pkg/module/repository/mocks"
	"github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// runFailingDelivery delivers one event to an endpoint that always answers 500 and returns the
// last state written for the event. Every request carries the event id so receivers can drop
// repeats.
func runFailingDelivery(t *testing.T, retryCount int) (repository.OutboxEvent, string) {
	t.Helper()
	t.Setenv("WEBHOOK_ALLOW_PRIVATE_TARGETS", "true")
	t.Setenv("APP_ENV", "development")

	var gotID string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID = r.Header.Get("X-Webhook-Event-Id")
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	txManager := &mocks.TransactionManager{}
	uow := &mocks.UnitOfWork{}
	outboxRepo := &mocks.OutboxRepository{}
	webhookRepo := &mocks.WebhookRepository{}

	event := repository.OutboxEvent{ID: "evt-1", CompanyID: "co-1", EventType: "PAYMENT_COMPLETED",
		Payload: `{}`, Status: repository.OutboxStatusFailed, RetryCount: retryCount}
	var last repository.OutboxEvent
	outboxRepo.On("ListPendingEvents", mock.Anything, 10).Return([]repository.OutboxEvent{event}, nil).Once()
	outboxRepo.On("UpdateEvent", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		last = *args.Get(1).(*repository.OutboxEvent)
	}).Return(nil)
	outboxRepo.On("CreateDeliveryLog", mock.Anything, mock.Anything).Return(nil)
	webhookRepo.On("ListByCompanyID", mock.Anything, "co-1").Return([]aggregate.WebhookEndpoint{
		{ID: "ep-1", CompanyID: "co-1", URL: server.URL, Secret: "s"},
	}, nil)
	uow.On("OutboxRepo").Return(outboxRepo)
	uow.On("WebhookRepo").Return(webhookRepo)
	txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		require.NoError(t, args.Get(1).(func(repository.UnitOfWork) error)(uow))
	}).Return(nil)
	txManager.On("ReadOnlyUOW").Return(uow)

	require.NoError(t, usecase.NewProcessOutboxUsecase(txManager).Execute(context.Background()))
	return last, gotID
}

func TestProcessOutbox_FailedDeliveryBacksOff(t *testing.T) {
	before := time.Now()
	last, gotID := runFailingDelivery(t, 0)

	assert.Equal(t, "evt-1", gotID)
	assert.Equal(t, repository.OutboxStatusFailed, last.Status)
	assert.Equal(t, 1, last.RetryCount)
	assert.WithinDuration(t, before.Add(time.Minute), last.NextRetryAt, 5*time.Second)
}

func TestProcessOutbox_BackoffNeverOverflows(t *testing.T) {
	before := time.Now()
	last, _ := runFailingDelivery(t, 40)

	assert.Equal(t, 41, last.RetryCount)
	assert.WithinDuration(t, before.Add(time.Hour), last.NextRetryAt, 5*time.Second)
}
