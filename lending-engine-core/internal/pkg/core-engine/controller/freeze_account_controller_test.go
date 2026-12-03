package controller_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/controller"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockFreezeAccountUsecase struct {
	mock.Mock
}

func (m *mockFreezeAccountUsecase) Execute(ctx context.Context, accountID string, unfreeze bool) (*response.AccountResponse, error) {
	args := m.Called(ctx, accountID, unfreeze)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*response.AccountResponse), args.Error(1)
}

func TestFreezeAccountController_HandleFreeze(t *testing.T) {
	tests := []struct {
		name           string
		accountID      string
		setupMocks     func(m *mockFreezeAccountUsecase)
		expectedStatus int
	}{
		{
			name:      "Success",
			accountID: "acc_123",
			setupMocks: func(m *mockFreezeAccountUsecase) {
				m.On("Execute", mock.Anything, "acc_123", false).Return(&response.AccountResponse{
					ID: "acc_123",
				}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Failure - empty ID",
			accountID:      "",
			setupMocks:     func(m *mockFreezeAccountUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "Failure - usecase error",
			accountID: "acc_123",
			setupMocks: func(m *mockFreezeAccountUsecase) {
				m.On("Execute", mock.Anything, "acc_123", false).Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockFreezeAccountUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewFreezeAccountController(m)

			req := httptest.NewRequest("PATCH", "/credit-accounts/"+tt.accountID+"/freeze", nil)
			if tt.accountID != "" {
				rctx := chi.NewRouteContext()
				rctx.URLParams.Add("id", tt.accountID)
				req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			}

			w := httptest.NewRecorder()
			ctrl.HandleFreeze(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}

func TestFreezeAccountController_HandleUnfreeze(t *testing.T) {
	tests := []struct {
		name           string
		accountID      string
		setupMocks     func(m *mockFreezeAccountUsecase)
		expectedStatus int
	}{
		{
			name:      "Success",
			accountID: "acc_123",
			setupMocks: func(m *mockFreezeAccountUsecase) {
				m.On("Execute", mock.Anything, "acc_123", true).Return(&response.AccountResponse{
					ID: "acc_123",
				}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Failure - empty ID",
			accountID:      "",
			setupMocks:     func(m *mockFreezeAccountUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "Failure - usecase error",
			accountID: "acc_123",
			setupMocks: func(m *mockFreezeAccountUsecase) {
				m.On("Execute", mock.Anything, "acc_123", true).Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockFreezeAccountUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewFreezeAccountController(m)

			req := httptest.NewRequest("PATCH", "/credit-accounts/"+tt.accountID+"/unfreeze", nil)
			if tt.accountID != "" {
				rctx := chi.NewRouteContext()
				rctx.URLParams.Add("id", tt.accountID)
				req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			}

			w := httptest.NewRecorder()
			ctrl.HandleUnfreeze(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
