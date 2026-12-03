package controller_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/controller"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockRestructureUsecase struct {
	mock.Mock
}

func (m *mockRestructureUsecase) Execute(ctx context.Context, accountID string, newRate string, newInstallments int, restructureFee string, reamortizationStrategy string, restructureFeeHandling string) error {
	args := m.Called(ctx, accountID, newRate, newInstallments, restructureFee, reamortizationStrategy, restructureFeeHandling)
	return args.Error(0)
}

func TestRestructureController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		accountID      string
		body           interface{}
		setupMocks     func(m *mockRestructureUsecase)
		expectedStatus int
	}{
		{
			name:      "Success",
			accountID: "acc_123",
			body: controller.RestructureRequest{
				InterestRate:                  "0.1500",
				RepaymentNumberOfInstallments: 6,
			},
			setupMocks: func(m *mockRestructureUsecase) {
				m.On("Execute", mock.Anything, "acc_123", "0.1500", 6, "", "", "").Return(nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Failure - empty id",
			accountID:      "",
			body:           controller.RestructureRequest{},
			setupMocks:     func(m *mockRestructureUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Failure - invalid request body",
			accountID:      "acc_123",
			body:           "{invalid json}",
			setupMocks:     func(m *mockRestructureUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "Failure - missing parameters",
			accountID: "acc_123",
			body: controller.RestructureRequest{
				InterestRate: "",
			},
			setupMocks:     func(m *mockRestructureUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "Failure - usecase error",
			accountID: "acc_123",
			body: controller.RestructureRequest{
				InterestRate:                  "0.1500",
				RepaymentNumberOfInstallments: 6,
			},
			setupMocks: func(m *mockRestructureUsecase) {
				m.On("Execute", mock.Anything, "acc_123", "0.1500", 6, "", "", "").Return(errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockRestructureUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewRestructureController(m)

			var buf bytes.Buffer
			if strBody, ok := tt.body.(string); ok {
				buf.WriteString(strBody)
			} else {
				_ = json.NewEncoder(&buf).Encode(tt.body)
			}

			req := httptest.NewRequest("POST", "/credit-accounts/"+tt.accountID+"/restructure", &buf)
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
