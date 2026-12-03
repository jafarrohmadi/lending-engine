package controller_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/internal/pkg/module/application/command"
	"github.com/crediq/core/internal/pkg/module/controller"
	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockCreateProductUsecase struct {
	mock.Mock
}

func (m *mockCreateProductUsecase) Execute(ctx context.Context, cmd command.CreateProductCommand) (*aggregate.CreditProduct, error) {
	args := m.Called(ctx, cmd)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*aggregate.CreditProduct), args.Error(1)
}

func TestCreateProductController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		setupMocks     func(m *mockCreateProductUsecase)
		expectedStatus int
	}{
		{
			name: "Success",
			body: `{"name": "test product", "repayment_structure": "AMORTIZED", "currency_code": "IDR", "min_loan_amount": "1000", "max_loan_amount": "5000", "min_tenor": 1, "max_tenor": 12, "interest_rate": "0.1", "interest_type": "FLAT"}`,
			setupMocks: func(m *mockCreateProductUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(&aggregate.CreditProduct{
					ID: "prod_123",
				}, nil).Once()
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "Failure - invalid request body",
			body:           `{invalid json}`,
			setupMocks:     func(m *mockCreateProductUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Failure - usecase error",
			body: `{"name": "test product", "repayment_structure": "AMORTIZED", "currency_code": "IDR", "min_loan_amount": "1000", "max_loan_amount": "5000", "min_tenor": 1, "max_tenor": 12, "interest_rate": "0.1", "interest_type": "FLAT"}`,
			setupMocks: func(m *mockCreateProductUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockCreateProductUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewCreateProductController(m)

			req := httptest.NewRequest("POST", "/products", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			ctrl.Handle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
