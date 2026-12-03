package controller_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/application/command"
	"github.com/crediq/core/internal/pkg/core-engine/controller"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockRecordPaymentUsecase struct {
	mock.Mock
}

func (m *mockRecordPaymentUsecase) Execute(ctx context.Context, accountID string, cmd command.RecordPaymentCommand) (*aggregate.CreditAccount, error) {
	args := m.Called(ctx, accountID, cmd)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*aggregate.CreditAccount), args.Error(1)
}

func TestRecordPaymentController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		accountID      string
		body           string
		setupMocks     func(m *mockRecordPaymentUsecase)
		expectedStatus int
	}{
		{
			name:      "Success",
			accountID: "acc_123",
			body:      `{"amount": "1000", "currency_code": "IDR", "payment_method": "VA", "payment_channel": "BNI"}`,
			setupMocks: func(m *mockRecordPaymentUsecase) {
				m.On("Execute", mock.Anything, "acc_123", mock.Anything).Return(&aggregate.CreditAccount{
					ID: "acc_123",
				}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Failure - invalid request body",
			accountID:      "acc_123",
			body:           `{invalid json}`,
			setupMocks:     func(m *mockRecordPaymentUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "Failure - usecase error",
			accountID: "acc_123",
			body:      `{"amount": "1000", "currency_code": "IDR", "payment_method": "VA", "payment_channel": "BNI"}`,
			setupMocks: func(m *mockRecordPaymentUsecase) {
				m.On("Execute", mock.Anything, "acc_123", mock.Anything).Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockRecordPaymentUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewRecordPaymentController(m)

			req := httptest.NewRequest("POST", "/credit-accounts/"+tt.accountID+"/payments", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			if tt.accountID != "" {
				rctx := chi.NewRouteContext()
				rctx.URLParams.Add("id", tt.accountID)
				req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			}

			w := httptest.NewRecorder()
			ctrl.Handle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
