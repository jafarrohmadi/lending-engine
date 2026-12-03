package usecase_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository/mocks"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestPublicCalculationUsecase_Execute(t *testing.T) {
	t.Run("ProductNotFound", func(t *testing.T) {
		repo := &mocks.ProductRepository{}
		repo.On("GetByID", mock.Anything, "non_existent").Return(nil, sql.ErrNoRows).Once()

		uc := usecase.NewPublicCalculationUsecase(repo)
		schedules, err := uc.Execute(context.Background(), "non_existent", "5000000.0000", nil, nil, nil, "")

		assert.Nil(t, schedules)
		assert.ErrorIs(t, err, usecase.ErrProductNotFound)
		repo.AssertExpectations(t)
	})

	t.Run("ProductNotSimulation", func(t *testing.T) {
		repo := &mocks.ProductRepository{}
		product := &aggregate.CreditProduct{
			ID:           "prod_123",
			IsSimulation: false,
		}
		repo.On("GetByID", mock.Anything, "prod_123").Return(product, nil).Once()

		uc := usecase.NewPublicCalculationUsecase(repo)
		schedules, err := uc.Execute(context.Background(), "prod_123", "5000000.0000", nil, nil, nil, "")

		assert.Nil(t, schedules)
		assert.ErrorIs(t, err, usecase.ErrProductNotSimulation)
		repo.AssertExpectations(t)
	})

	t.Run("InvalidPrincipal", func(t *testing.T) {
		repo := &mocks.ProductRepository{}
		product := &aggregate.CreditProduct{
			ID:           "prod_123",
			IsSimulation: true,
		}
		repo.On("GetByID", mock.Anything, "prod_123").Return(product, nil).Once()

		uc := usecase.NewPublicCalculationUsecase(repo)
		schedules, err := uc.Execute(context.Background(), "prod_123", "invalid-principal", nil, nil, nil, "")

		assert.Nil(t, schedules)
		assert.ErrorIs(t, err, usecase.ErrInvalidPrincipal)
		repo.AssertExpectations(t)
	})

	t.Run("SuccessCalculation", func(t *testing.T) {
		repo := &mocks.ProductRepository{}
		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.1000",
			InterestType:                  string(valueobject.InterestTypeDecliningBalance),
			RepaymentNumberOfInstallments: 12,
			RepaymentPeriodUnit:           string(valueobject.PeriodMonth),
			DaysInYear:                    string(valueobject.DaysInYear365),
		}
		repo.On("GetByID", mock.Anything, "prod_123").Return(product, nil).Once()

		uc := usecase.NewPublicCalculationUsecase(repo)
		schedules, err := uc.Execute(context.Background(), "prod_123", "5000000.0000", nil, nil, nil, "")

		assert.NoError(t, err)
		assert.Len(t, schedules, 12)
		repo.AssertExpectations(t)
	})

	t.Run("SuccessCalculationWithOverrides", func(t *testing.T) {
		repo := &mocks.ProductRepository{}
		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.1000",
			InterestType:                  string(valueobject.InterestTypeFlat),
			RepaymentNumberOfInstallments: 12,
			RepaymentPeriodUnit:           string(valueobject.PeriodMonth),
			DaysInYear:                    string(valueobject.DaysInYear360),
		}
		repo.On("GetByID", mock.Anything, "prod_123").Return(product, nil).Once()

		tenorOverride := 8
		rateOverride := "0.10"

		uc := usecase.NewPublicCalculationUsecase(repo)
		schedules, err := uc.Execute(context.Background(), "prod_123", "5000000.0000", &tenorOverride, &rateOverride, nil, "")

		assert.NoError(t, err)
		assert.Len(t, schedules, 8)
		repo.AssertExpectations(t)
	})
}
