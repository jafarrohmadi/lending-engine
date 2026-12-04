package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crediq/core/internal/pkg/module/application/command"
	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/crediq/core/internal/pkg/module/repository"
	"github.com/crediq/core/internal/pkg/module/repository/mocks"
	"github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateProductUsecase_Execute(t *testing.T) {
	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, productRepo *mocks.ProductRepository)
		cmd       command.CreateProductCommand
		check     func(t *testing.T, res *aggregate.CreditProduct, err error)
	}{
		{
			name: "Success create product",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, productRepo *mocks.ProductRepository) {
				productRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				uow.On("ProductRepo").Return(productRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			cmd: command.CreateProductCommand{
				CompanyID:          "comp-123",
				Name:               "Test Product",
				RepaymentStructure: "INSTALLMENT_BASED",
				CurrencyCode:       "IDR",
				MinLoanAmount:      "1000",
				MaxLoanAmount:      "5000",
				InterestRate:        "0.10",
				InterestType:        "FLAT",
				RepaymentPeriodUnit: "MONTHS",
			},
			check: func(t *testing.T, res *aggregate.CreditProduct, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, "Test Product", res.Name)
				assert.Equal(t, "365", res.DaysInYear) // Defaulted
			},
		},
		{
			name: "Failure - db error",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, productRepo *mocks.ProductRepository) {
				productRepo.On("Create", mock.Anything, mock.Anything).Return(errors.New("db error")).Once()
				uow.On("ProductRepo").Return(productRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.Error(t, err)
				}).Return(errors.New("db error")).Once()
			},
			cmd: command.CreateProductCommand{RepaymentStructure: "INSTALLMENT_BASED", RepaymentPeriodUnit: "MONTHS"},
			check: func(t *testing.T, res *aggregate.CreditProduct, err error) {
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

			uc := usecase.NewCreateProductUsecase(txManager)
			res, err := uc.Execute(context.Background(), tt.cmd)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			productRepo.AssertExpectations(t)
		})
	}
}
