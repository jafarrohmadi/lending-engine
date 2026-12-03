package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crediq/core/internal/pkg/module/application/view"
	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/crediq/core/internal/pkg/module/repository/mocks"
	"github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestGetProductUsecase_Execute(t *testing.T) {
	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, productRepo *mocks.ProductRepository)
		productID string
		check     func(t *testing.T, res *view.ProductView, err error)
	}{
		{
			name: "Success get product",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, productRepo *mocks.ProductRepository) {
				product := &aggregate.CreditProduct{
					ID:                 "prod-123",
					CompanyID:          "comp-456",
					Name:               "Test Product",
					RepaymentStructure: "INSTALLMENT_BASED",
					CurrencyCode:       "IDR",
					InterestRate:       "0.10",
				}
				productRepo.On("GetByID", mock.Anything, "prod-123").Return(product, nil).Once()
				uow.On("ProductRepo").Return(productRepo).Once()
				txManager.On("ReadOnlyUOW").Return(uow).Once()
			},
			productID: "prod-123",
			check: func(t *testing.T, res *view.ProductView, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, "prod-123", res.ID)
			},
		},
		{
			name: "Failure - product not found",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, productRepo *mocks.ProductRepository) {
				productRepo.On("GetByID", mock.Anything, "prod-123").Return(nil, errors.New("not found")).Once()
				uow.On("ProductRepo").Return(productRepo).Once()
				txManager.On("ReadOnlyUOW").Return(uow).Once()
			},
			productID: "prod-123",
			check: func(t *testing.T, res *view.ProductView, err error) {
				assert.Error(t, err)
				assert.Nil(t, res)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			productRepo := &mocks.ProductRepository{}

			tt.setupMocks(txManager, uow, productRepo)

			uc := usecase.NewGetProductUsecase(txManager)
			res, err := uc.Execute(context.Background(), tt.productID)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			productRepo.AssertExpectations(t)
		})
	}
}
