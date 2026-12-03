package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/application/view"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/repository/mocks"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestListTransactionsUsecase_Execute(t *testing.T) {
	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txnRepo *mocks.TransactionRepository)
		accountID string
		check     func(t *testing.T, res []view.TransactionView, err error)
	}{
		{
			name: "Success list transactions",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txnRepo *mocks.TransactionRepository) {
				account := &aggregate.CreditAccount{
					ID: "acc-123",
				}
				transactions := []entity.CreditTransaction{
					{
						ID:              "txn-1",
						CompanyID:       "comp-456",
						AccountID:       "acc-123",
						EntryType:       "DEBIT",
						TransactionType: "DISBURSEMENT",
						Amount:          "100.0000",
						CurrencyCode:    "IDR",
						CreatedAt:       time.Now(),
					},
				}
				accountRepo.On("GetByID", mock.Anything, "acc-123").Return(account, nil).Once()
				txnRepo.On("ListByAccountID", mock.Anything, "acc-123").Return(transactions, nil).Once()

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("TransactionRepo").Return(txnRepo)

				txManager.On("ReadOnlyUOW").Return(uow).Twice()
			},
			accountID: "acc-123",
			check: func(t *testing.T, res []view.TransactionView, err error) {
				assert.NoError(t, err)
				assert.Len(t, res, 1)
				assert.Equal(t, "txn-1", res[0].ID)
			},
		},
		{
			name: "Failure - account not found",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txnRepo *mocks.TransactionRepository) {
				accountRepo.On("GetByID", mock.Anything, "acc-123").Return(nil, errors.New("not found")).Once()
				uow.On("AccountRepo").Return(accountRepo).Once()
				txManager.On("ReadOnlyUOW").Return(uow).Once()
			},
			accountID: "acc-123",
			check: func(t *testing.T, res []view.TransactionView, err error) {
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
			txnRepo := &mocks.TransactionRepository{}

			tt.setupMocks(txManager, uow, accountRepo, txnRepo)

			uc := usecase.NewListTransactionsUsecase(txManager)
			res, err := uc.Execute(context.Background(), tt.accountID)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
			txnRepo.AssertExpectations(t)
		})
	}
}
