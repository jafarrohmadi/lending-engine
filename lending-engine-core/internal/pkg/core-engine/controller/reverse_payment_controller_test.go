package controller_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/controller"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockReversePaymentUsecase struct {
	mock.Mock
}

func (m *mockReversePaymentUsecase) Execute(ctx context.Context, paymentID string) error {
	args := m.Called(ctx, paymentID)
	return args.Error(0)
}

func TestReversePaymentController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		paymentID      string
		setupMocks     func(m *mockReversePaymentUsecase)
		expectedStatus int
	}{
		{
			name:      "Success",
			paymentID: "pay_123",
			setupMocks: func(m *mockReversePaymentUsecase) {
				m.On("Execute", mock.Anything, "pay_123").Return(nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:      "Failure - usecase error",
			paymentID: "pay_123",
			setupMocks: func(m *mockReversePaymentUsecase) {
				m.On("Execute", mock.Anything, "pay_123").Return(errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockReversePaymentUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewReversePaymentController(m)

			req := httptest.NewRequest("POST", "/payments/"+tt.paymentID+"/reverse", nil)
			if tt.paymentID != "" {
				rctx := chi.NewRouteContext()
				rctx.URLParams.Add("id", tt.paymentID)
				req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			}

			w := httptest.NewRecorder()
			ctrl.Handle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
