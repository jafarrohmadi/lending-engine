package controller_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/application/view"
	"github.com/crediq/core/internal/pkg/core-engine/controller"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockListPaymentsUsecase struct {
	mock.Mock
}

func (m *mockListPaymentsUsecase) Execute(ctx context.Context, accountID string) ([]view.PaymentView, error) {
	args := m.Called(ctx, accountID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]view.PaymentView), args.Error(1)
}

func TestListPaymentsController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		accountID      string
		setupMocks     func(m *mockListPaymentsUsecase)
		expectedStatus int
	}{
		{
			name:      "Success",
			accountID: "acc_123",
			setupMocks: func(m *mockListPaymentsUsecase) {
				m.On("Execute", mock.Anything, "acc_123").Return([]view.PaymentView{}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Failure - empty ID",
			accountID:      "",
			setupMocks:     func(m *mockListPaymentsUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "Failure - usecase error",
			accountID: "acc_123",
			setupMocks: func(m *mockListPaymentsUsecase) {
				m.On("Execute", mock.Anything, "acc_123").Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockListPaymentsUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewListPaymentsController(m)

			req := httptest.NewRequest("GET", "/credit-accounts/"+tt.accountID+"/payments", nil)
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
