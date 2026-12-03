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
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockCreateTransactionUsecase struct {
	mock.Mock
}

func (m *mockCreateTransactionUsecase) Execute(ctx context.Context, cmd command.CreateTransactionCommand) (*entity.CreditTransaction, error) {
	args := m.Called(ctx, cmd)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.CreditTransaction), args.Error(1)
}

func TestCreateTransactionController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		setupMocks     func(m *mockCreateTransactionUsecase)
		expectedStatus int
	}{
		{
			name: "Success",
			body: `{"account_id": "acc_123", "entry_type": "DEBIT", "transaction_type": "LOAN_DRAWDOWN", "amount": "1000", "currency_code": "IDR", "description": "test"}`,
			setupMocks: func(m *mockCreateTransactionUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(&entity.CreditTransaction{
					ID:              "tx_123",
					AccountID:       "acc_123",
					EntryType:       "DEBIT",
					TransactionType: "LOAN_DRAWDOWN",
					Amount:          "1000",
					CurrencyCode:    "IDR",
					Description:     "test",
				}, nil).Once()
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "Failure - invalid request body",
			body:           `{invalid json}`,
			setupMocks:     func(m *mockCreateTransactionUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Failure - usecase error",
			body: `{"account_id": "acc_123", "entry_type": "DEBIT", "transaction_type": "LOAN_DRAWDOWN", "amount": "1000", "currency_code": "IDR", "description": "test"}`,
			setupMocks: func(m *mockCreateTransactionUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockCreateTransactionUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewCreateTransactionController(m)

			req := httptest.NewRequest("POST", "/transactions", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			ctrl.Handle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
