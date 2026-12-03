package controller_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/internal/delivery/rest/request"
	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/controller"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockDisburseLoanUsecase struct {
	mock.Mock
}

func (m *mockDisburseLoanUsecase) Execute(ctx context.Context, accountID string, req request.DisburseLoanRequest) (*response.AccountResponse, error) {
	args := m.Called(ctx, accountID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*response.AccountResponse), args.Error(1)
}

func TestDisburseLoanController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		accountID      string
		body           string
		setupMocks     func(m *mockDisburseLoanUsecase)
		expectedStatus int
	}{
		{
			name:      "Success",
			accountID: "acc_123",
			body:      `{"disbursed_principal": "1000", "disbursed_date": "2026-07-08T00:00:00Z"}`,
			setupMocks: func(m *mockDisburseLoanUsecase) {
				m.On("Execute", mock.Anything, "acc_123", mock.Anything).Return(&response.AccountResponse{
					ID: "acc_123",
				}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Failure - invalid json body",
			accountID:      "acc_123",
			body:           `{invalid json}`,
			setupMocks:     func(m *mockDisburseLoanUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "Failure - usecase error",
			accountID: "acc_123",
			body:      `{"disbursed_principal": "1000", "disbursed_date": "2026-07-08T00:00:00Z"}`,
			setupMocks: func(m *mockDisburseLoanUsecase) {
				m.On("Execute", mock.Anything, "acc_123", mock.Anything).Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockDisburseLoanUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewDisburseLoanController(m)

			req := httptest.NewRequest("POST", "/credit-accounts/"+tt.accountID+"/disburse", bytes.NewBufferString(tt.body))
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
