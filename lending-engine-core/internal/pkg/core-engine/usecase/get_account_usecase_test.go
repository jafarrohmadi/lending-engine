package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/application/view"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository/mocks"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestGetAccountUsecase_Execute(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository)
		accountID string
		check     func(t *testing.T, res *view.AccountDetailView, err error)
	}{
		{
			name: "Success get account detail",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository) {
				account := &aggregate.CreditAccount{
					ID:                  "acc-123",
					CompanyID:           "comp-456",
					UserID:              "user-789",
					State:               valueobject.AccountStateActive,
					CurrencyCode:        "IDR",
					CreditLimit:         "5000.0000",
					OriginalPrincipal:   "1000.0000",
					EodBalancePrincipal: "1000.0000",
					NextDueDate:         &now,
					CreatedAt:           now,
				}
				accountRepo.On("GetByID", mock.Anything, "acc-123").Return(account, nil).Once()
				uow.On("AccountRepo").Return(accountRepo).Once()
				txManager.On("ReadOnlyUOW").Return(uow).Once()
			},
			accountID: "acc-123",
			check: func(t *testing.T, res *view.AccountDetailView, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, "acc-123", res.ID)
				assert.Equal(t, "ACTIVE", res.State)
			},
		},
		{
			name: "Failure - account not found",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository) {
				accountRepo.On("GetByID", mock.Anything, "acc-123").Return(nil, errors.New("not found")).Once()
				uow.On("AccountRepo").Return(accountRepo).Once()
				txManager.On("ReadOnlyUOW").Return(uow).Once()
			},
			accountID: "acc-123",
			check: func(t *testing.T, res *view.AccountDetailView, err error) {
				assert.Error(t, err)
				assert.Nil(t, res)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			accountRepo := &mocks.AccountRepository{}

			tt.setupMocks(txManager, uow, accountRepo)

			uc := usecase.NewGetAccountUsecase(txManager)
			res, err := uc.Execute(context.Background(), tt.accountID)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
		})
	}
}
