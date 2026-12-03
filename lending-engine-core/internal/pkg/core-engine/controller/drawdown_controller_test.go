package controller_test

import (
	"bytes"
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

type mockDrawdownUsecase struct {
	mock.Mock
}

func (m *mockDrawdownUsecase) Authorize(ctx context.Context, accountID string, amount float64) (string, error) {
	args := m.Called(ctx, accountID, amount)
	return args.String(0), args.Error(1)
}

func (m *mockDrawdownUsecase) Settle(ctx context.Context, accountID string, drawdownID string, amount float64) error {
	args := m.Called(ctx, accountID, drawdownID, amount)
	return args.Error(0)
}

func TestDrawdownController_Authorize(t *testing.T) {
	tests := []struct {
		name           string
		accountID      string
		body           string
		setupMocks     func(m *mockDrawdownUsecase)
		expectedStatus int
	}{
		{
			name:      "Success",
			accountID: "acc_123",
			body:      `{"amount": 500}`,
			setupMocks: func(m *mockDrawdownUsecase) {
				m.On("Authorize", mock.Anything, "acc_123", float64(500)).Return("draw_123", nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Failure - missing account ID",
			accountID:      "",
			body:           `{"amount": 500}`,
			setupMocks:     func(m *mockDrawdownUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Failure - invalid body",
			accountID:      "acc_123",
			body:           `{invalid json}`,
			setupMocks:     func(m *mockDrawdownUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Failure - zero amount",
			accountID:      "acc_123",
			body:           `{"amount": 0}`,
			setupMocks:     func(m *mockDrawdownUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "Failure - usecase error",
			accountID: "acc_123",
			body:      `{"amount": 500}`,
			setupMocks: func(m *mockDrawdownUsecase) {
				m.On("Authorize", mock.Anything, "acc_123", float64(500)).Return("", errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockDrawdownUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewDrawdownController(m)

			req := httptest.NewRequest("POST", "/credit-accounts/"+tt.accountID+"/drawdowns/authorize", bytes.NewBufferString(tt.body))
			if tt.accountID != "" {
				rctx := chi.NewRouteContext()
				rctx.URLParams.Add("id", tt.accountID)
				req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			}

			w := httptest.NewRecorder()
			ctrl.Authorize(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}

func TestDrawdownController_Settle(t *testing.T) {
	tests := []struct {
		name           string
		accountID      string
		drawdownID     string
		body           string
		setupMocks     func(m *mockDrawdownUsecase)
		expectedStatus int
	}{
		{
			name:       "Success with amount",
			accountID:  "acc_123",
			drawdownID: "draw_123",
			body:       `{"amount": 500}`,
			setupMocks: func(m *mockDrawdownUsecase) {
				m.On("Settle", mock.Anything, "acc_123", "draw_123", float64(500)).Return(nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:       "Success with settlement_amount",
			accountID:  "acc_123",
			drawdownID: "draw_123",
			body:       `{"settlement_amount": 500}`,
			setupMocks: func(m *mockDrawdownUsecase) {
				m.On("Settle", mock.Anything, "acc_123", "draw_123", float64(500)).Return(nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Failure - missing params",
			accountID:      "",
			drawdownID:     "",
			body:           `{"amount": 500}`,
			setupMocks:     func(m *mockDrawdownUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Failure - zero amount",
			accountID:      "acc_123",
			drawdownID:     "draw_123",
			body:           `{"amount": 0}`,
			setupMocks:     func(m *mockDrawdownUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:       "Failure - usecase error",
			accountID:  "acc_123",
			drawdownID: "draw_123",
			body:       `{"amount": 500}`,
			setupMocks: func(m *mockDrawdownUsecase) {
				m.On("Settle", mock.Anything, "acc_123", "draw_123", float64(500)).Return(errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockDrawdownUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewDrawdownController(m)

			req := httptest.NewRequest("POST", "/credit-accounts/"+tt.accountID+"/drawdowns/"+tt.drawdownID+"/settle", bytes.NewBufferString(tt.body))
			rctx := chi.NewRouteContext()
			if tt.accountID != "" {
				rctx.URLParams.Add("id", tt.accountID)
			}
			if tt.drawdownID != "" {
				rctx.URLParams.Add("drawdown_id", tt.drawdownID)
			}
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			w := httptest.NewRecorder()
			ctrl.Settle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
