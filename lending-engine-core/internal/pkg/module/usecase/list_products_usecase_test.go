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

func TestListProductsUsecase_Execute(t *testing.T) {
	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, productRepo *mocks.ProductRepository)
		companyID string
		check     func(t *testing.T, res []view.ProductView, err error)
	}{
		{
			name: "Success list products",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, productRepo *mocks.ProductRepository) {
				products := []aggregate.CreditProduct{
					{
						ID:                 "prod-1",
						CompanyID:          "comp-123",
						Name:               "Test Product",
						RepaymentStructure: "INSTALLMENT_BASED",
						CurrencyCode:       "IDR",
						InterestRate:       "0.10",
					},
				}
				productRepo.On("ListByCompanyID", mock.Anything, "comp-123").Return(products, nil).Once()
				uow.On("ProductRepo").Return(productRepo).Once()
				txManager.On("ReadOnlyUOW").Return(uow).Once()
			},
			companyID: "comp-123",
			check: func(t *testing.T, res []view.ProductView, err error) {
				assert.NoError(t, err)
				assert.Len(t, res, 1)
				assert.Equal(t, "prod-1", res[0].ID)
			},
		},
		{
			name: "Failure - db error",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, productRepo *mocks.ProductRepository) {
				productRepo.On("ListByCompanyID", mock.Anything, "comp-123").Return([]aggregate.CreditProduct(nil), errors.New("db error")).Once()
				uow.On("ProductRepo").Return(productRepo).Once()
				txManager.On("ReadOnlyUOW").Return(uow).Once()
			},
			companyID: "comp-123",
			check: func(t *testing.T, res []view.ProductView, err error) {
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

			uc := usecase.NewListProductsUsecase(txManager)
			res, err := uc.Execute(context.Background(), tt.companyID)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			productRepo.AssertExpectations(t)
		})
	}
}
