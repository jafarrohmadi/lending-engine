package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/application/command"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/internal/pkg/core-engine/repository/mocks"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestOriginateAccountUsecase_Execute(t *testing.T) {
	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, productRepo *mocks.ProductRepository, accountRepo *mocks.AccountRepository)
		cmd       command.OriginateAccountCommand
		check     func(t *testing.T, res *aggregate.CreditAccount, err error)
	}{
		{
			name: "Success originate account",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, productRepo *mocks.ProductRepository, accountRepo *mocks.AccountRepository) {
				product := &aggregate.CreditProduct{
					ID:                            "prod-123",
					RepaymentStructure:            "INSTALLMENT_BASED",
					RepaymentNumberOfInstallments: 12,
					RepaymentPeriodUnit:           "MONTH",
					InterestRate:                  "0.10",
					InterestType:                  "FLAT",
					DaysInYear:                    "360",
					PenaltyRate:                   "0.01",
					RepaymentAllocationOrder:      "FEES,PENALTIES,INTEREST,PRINCIPAL",
					OverpaymentHandling:           "PREPAYMENT",
					MinimumPaymentPercentage:      "0.2500",
				}
				productRepo.On("GetByID", mock.Anything, "prod-123").Return(product, nil).Once()
				accountRepo.On("Create", mock.Anything, mock.AnythingOfType("*aggregate.CreditAccount")).Return(nil).Once()
				uow.On("ProductRepo").Return(productRepo)
				uow.On("AccountRepo").Return(accountRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			cmd: command.OriginateAccountCommand{
				CompanyID:        "comp-456",
				ProductVersionID: "prod-123",
				UserID:           "user-789",
				CurrencyCode:     "IDR",
				CreditLimit:      "10000.0000",
				BillingCycleDate: 15,
			},
			check: func(t *testing.T, res *aggregate.CreditAccount, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, "comp-456", res.CompanyID)
				assert.Equal(t, "prod-123", res.ProductVersionID)
				assert.Equal(t, "0.2500", res.MinimumPaymentPercentage, "F-42: snapshotted from the product")
				assert.Equal(t, "user-789", res.UserID)
				assert.Equal(t, 15, res.BillingCycleDate)
			},
		},
		{
			name: "Failure - product not found",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, productRepo *mocks.ProductRepository, accountRepo *mocks.AccountRepository) {
				productRepo.On("GetByID", mock.Anything, "prod-123").Return(nil, errors.New("product not found")).Once()
				uow.On("ProductRepo").Return(productRepo).Once()

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.Error(t, err)
				}).Return(errors.New("product not found")).Once()
			},
			cmd: command.OriginateAccountCommand{
				CompanyID:        "comp-456",
				ProductVersionID: "prod-123",
				UserID:           "user-789",
				CurrencyCode:     "IDR",
				CreditLimit:      "10000.0000",
				BillingCycleDate: 15,
			},
			check: func(t *testing.T, res *aggregate.CreditAccount, err error) {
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
			accountRepo := &mocks.AccountRepository{}

			tt.setupMocks(txManager, uow, productRepo, accountRepo)

			uc := usecase.NewOriginateAccountUsecase(txManager)
			res, err := uc.Execute(context.Background(), tt.cmd)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			productRepo.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
		})
	}
}
