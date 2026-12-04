package controller_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/controller"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockEarlySettlementUsecase struct {
	mock.Mock
}

func (m *mockEarlySettlementUsecase) GetQuote(ctx context.Context, accountID string) (*usecase.EarlySettlementQuoteResponse, error) {
	args := m.Called(ctx, accountID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*usecase.EarlySettlementQuoteResponse), args.Error(1)
}

func (m *mockEarlySettlementUsecase) Execute(ctx context.Context, accountID string, companyID, idempotencyKey, amount, method, channel, ref string) error {
	args := m.Called(ctx, accountID, companyID, idempotencyKey, amount, method, channel, ref)
	return args.Error(0)
}

func TestEarlySettlementController_GetQuote(t *testing.T) {
	tests := []struct {
		name           string
		accountID      string
		setupMocks     func(m *mockEarlySettlementUsecase)
		expectedStatus int
	}{
		{
			name:      "Success",
			accountID: "acc_123",
			setupMocks: func(m *mockEarlySettlementUsecase) {
				m.On("GetQuote", mock.Anything, "acc_123").Return(&usecase.EarlySettlementQuoteResponse{
					TotalSettlementAmount: "1200",
				}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Failure - empty ID",
			accountID:      "",
			setupMocks:     func(m *mockEarlySettlementUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "Failure - usecase error",
			accountID: "acc_123",
			setupMocks: func(m *mockEarlySettlementUsecase) {
				m.On("GetQuote", mock.Anything, "acc_123").Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockEarlySettlementUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewEarlySettlementController(m)

			req := httptest.NewRequest("GET", "/credit-accounts/"+tt.accountID+"/early-settlement-quote", nil)
			if tt.accountID != "" {
				rctx := chi.NewRouteContext()
				rctx.URLParams.Add("id", tt.accountID)
				req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			}

			w := httptest.NewRecorder()
			ctrl.GetQuote(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}

func TestEarlySettlementController_Settle(t *testing.T) {
	tests := []struct {
		name           string
		accountID      string
		body           string
		setupMocks     func(m *mockEarlySettlementUsecase)
		expectedStatus int
	}{
		{
			name:      "Success",
			accountID: "acc_123",
			body:      `{"company_id": "comp_123", "idempotency_key": "idem_123", "amount": "1000", "payment_method": "VA", "payment_channel": "BNI", "external_reference": "ref_123"}`,
			setupMocks: func(m *mockEarlySettlementUsecase) {
				m.On("Execute", mock.Anything, "acc_123", "", "", mock.Anything, "VA", "BNI", "ref_123").Return(nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Failure - empty ID",
			accountID:      "",
			body:           `{"company_id": "comp_123"}`,
			setupMocks:     func(m *mockEarlySettlementUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Failure - invalid JSON",
			accountID:      "acc_123",
			body:           `{invalid json}`,
			setupMocks:     func(m *mockEarlySettlementUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "Failure - usecase error",
			accountID: "acc_123",
			body:      `{"company_id": "comp_123", "idempotency_key": "idem_123", "amount": "1000", "payment_method": "VA", "payment_channel": "BNI", "external_reference": "ref_123"}`,
			setupMocks: func(m *mockEarlySettlementUsecase) {
				m.On("Execute", mock.Anything, "acc_123", "", "", mock.Anything, "VA", "BNI", "ref_123").Return(errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockEarlySettlementUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewEarlySettlementController(m)

			req := httptest.NewRequest("POST", "/credit-accounts/"+tt.accountID+"/early-settle", bytes.NewBufferString(tt.body))
			if tt.accountID != "" {
				rctx := chi.NewRouteContext()
				rctx.URLParams.Add("id", tt.accountID)
				req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			}

			w := httptest.NewRecorder()
			ctrl.Settle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
