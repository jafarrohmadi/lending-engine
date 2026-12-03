package controller_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/internal/pkg/module/application/command"
	"github.com/crediq/core/internal/pkg/module/controller"
	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockRegisterWebhookUsecase struct {
	mock.Mock
}

func (m *mockRegisterWebhookUsecase) Execute(ctx context.Context, cmd command.RegisterWebhookCommand) (*aggregate.WebhookEndpoint, []string, error) {
	args := m.Called(ctx, cmd)
	if args.Get(0) == nil {
		return nil, nil, args.Error(2)
	}
	return args.Get(0).(*aggregate.WebhookEndpoint), args.Get(1).([]string), args.Error(2)
}

func TestRegisterWebhookController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		setupMocks     func(m *mockRegisterWebhookUsecase)
		expectedStatus int
	}{
		{
			name: "Success",
			body: `{"url": "https://example.com/webhook", "events": ["loan.disbursed"]}`,
			setupMocks: func(m *mockRegisterWebhookUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(&aggregate.WebhookEndpoint{
					ID: "wh_123",
				}, []string{"loan.disbursed"}, nil).Once()
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "Failure - invalid request body",
			body:           `{invalid json}`,
			setupMocks:     func(m *mockRegisterWebhookUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Failure - usecase error",
			body: `{"url": "https://example.com/webhook", "events": ["loan.disbursed"]}`,
			setupMocks: func(m *mockRegisterWebhookUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(nil, nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockRegisterWebhookUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewRegisterWebhookController(m)

			req := httptest.NewRequest("POST", "/webhooks", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			ctrl.Handle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
