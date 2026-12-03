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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockOriginateAccountUsecase struct {
	mock.Mock
}

func (m *mockOriginateAccountUsecase) Execute(ctx context.Context, cmd command.OriginateAccountCommand) (*aggregate.CreditAccount, error) {
	args := m.Called(ctx, cmd)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*aggregate.CreditAccount), args.Error(1)
}

func TestOriginateAccountController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		setupMocks     func(m *mockOriginateAccountUsecase)
		expectedStatus int
	}{
		{
			name: "Success",
			body: `{"company_id": "comp_123", "user_id": "user_123", "credit_product_id": "prod_123", "currency_code": "IDR", "credit_limit": "100000"}`,
			setupMocks: func(m *mockOriginateAccountUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(&aggregate.CreditAccount{
					ID: "acc_123",
				}, nil).Once()
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "Failure - invalid request body",
			body:           `{invalid json}`,
			setupMocks:     func(m *mockOriginateAccountUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Failure - usecase error",
			body: `{"company_id": "comp_123", "user_id": "user_123", "credit_product_id": "prod_123", "currency_code": "IDR", "credit_limit": "100000"}`,
			setupMocks: func(m *mockOriginateAccountUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockOriginateAccountUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewOriginateAccountController(m)

			req := httptest.NewRequest("POST", "/credit-accounts", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			ctrl.Handle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
