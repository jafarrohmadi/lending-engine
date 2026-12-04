package usecase_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/crediq/core/internal/pkg/module/repository"
	"github.com/crediq/core/internal/pkg/module/repository/mocks"
	"github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestProcessOutboxUsecase_Execute(t *testing.T) {
	// The receiver in this test is a local httptest server; webhook delivery refuses private addresses
	// unless this development opt-in is set.
	t.Setenv("WEBHOOK_ALLOW_PRIVATE_TARGETS", "true")
	t.Setenv("APP_ENV", "development")
	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, outboxRepo *mocks.OutboxRepository, webhookRepo *mocks.WebhookRepository, serverURL string)
		check     func(t *testing.T, err error, receivedPayload string)
	}{
		{
			name: "Success process outbox event and deliver to webhook",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, outboxRepo *mocks.OutboxRepository, webhookRepo *mocks.WebhookRepository, serverURL string) {
				event := repository.OutboxEvent{
					ID:          "evt-123",
					CompanyID:   "comp-456",
					EventType:   "ACCOUNT_APPROVED",
					Payload:     `{"account_id":"acc-1"}`,
					Status:      repository.OutboxStatusPending,
				}
				endpoints := []aggregate.WebhookEndpoint{
					{
						ID:        "ep-1",
						CompanyID: "comp-456",
						URL:       serverURL,
						Secret:    "supersecret",
					},
				}

				outboxRepo.On("ListPendingEvents", mock.Anything, 10).Return([]repository.OutboxEvent{event}, nil).Once()
				outboxRepo.On("UpdateEvent", mock.Anything, mock.Anything).Return(nil).Run(func(args mock.Arguments) {
					evt := args.Get(1).(*repository.OutboxEvent)
					assert.NotEmpty(t, evt.Status)
				})
				webhookRepo.On("ListByCompanyID", mock.Anything, "comp-456").Return(endpoints, nil).Once()
				outboxRepo.On("CreateDeliveryLog", mock.Anything, mock.Anything).Return(nil).Once()

				uow.On("OutboxRepo").Return(outboxRepo)
				uow.On("WebhookRepo").Return(webhookRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil)

				txManager.On("ReadOnlyUOW").Return(uow).Once()
			},
			check: func(t *testing.T, err error, receivedPayload string) {
				assert.NoError(t, err)
				assert.Equal(t, `{"account_id":"acc-1"}`, receivedPayload)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			outboxRepo := &mocks.OutboxRepository{}
			webhookRepo := &mocks.WebhookRepository{}

			// Setup local test server
			receivedPayload := ""
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				receivedPayload = string(body)
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("ok"))
			}))
			defer server.Close()

			tt.setupMocks(txManager, uow, outboxRepo, webhookRepo, server.URL)

			uc := usecase.NewProcessOutboxUsecase(txManager)
			err := uc.Execute(context.Background())

			tt.check(t, err, receivedPayload)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			outboxRepo.AssertExpectations(t)
			webhookRepo.AssertExpectations(t)
		})
	}
}
