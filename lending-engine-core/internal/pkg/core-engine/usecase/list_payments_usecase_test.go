package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/application/view"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/repository/mocks"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestListPaymentsUsecase_Execute(t *testing.T) {
	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, paymentRepo *mocks.PaymentRepository)
		accountID string
		check     func(t *testing.T, res []view.PaymentView, err error)
	}{
		{
			name: "Success list payments",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, paymentRepo *mocks.PaymentRepository) {
				account := &aggregate.CreditAccount{
					ID: "acc-123",
				}
				payments := []aggregate.Payment{
					{
						ID:             "pay-1",
						Status:         "COMPLETED",
						Amount:         "100.0000",
						CurrencyCode:   "IDR",
						IdempotencyKey: "idem-1",
						CreatedAt:      time.Now(),
					},
				}
				accountRepo.On("GetByID", mock.Anything, "acc-123").Return(account, nil).Once()
				paymentRepo.On("ListByAccountID", mock.Anything, "acc-123").Return(payments, nil).Once()

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("PaymentRepo").Return(paymentRepo)

				txManager.On("ReadOnlyUOW").Return(uow).Twice()
			},
			accountID: "acc-123",
			check: func(t *testing.T, res []view.PaymentView, err error) {
				assert.NoError(t, err)
				assert.Len(t, res, 1)
				assert.Equal(t, "pay-1", res[0].ID)
			},
		},
		{
			name: "Failure - account not found",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, paymentRepo *mocks.PaymentRepository) {
				accountRepo.On("GetByID", mock.Anything, "acc-123").Return(nil, errors.New("not found")).Once()
				uow.On("AccountRepo").Return(accountRepo).Once()
				txManager.On("ReadOnlyUOW").Return(uow).Once()
			},
			accountID: "acc-123",
			check: func(t *testing.T, res []view.PaymentView, err error) {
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
			paymentRepo := &mocks.PaymentRepository{}

			tt.setupMocks(txManager, uow, accountRepo, paymentRepo)

			uc := usecase.NewListPaymentsUsecase(txManager)
			res, err := uc.Execute(context.Background(), tt.accountID)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
			paymentRepo.AssertExpectations(t)
		})
	}
}
