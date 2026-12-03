package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/internal/pkg/core-engine/repository/mocks"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestFreezeAccountUsecase_Execute(t *testing.T) {
	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository)
		accountID string
		unfreeze  bool
		check     func(t *testing.T, res *response.AccountResponse, err error)
	}{
		{
			name: "Success freeze ACTIVE account",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository) {
				account := &aggregate.CreditAccount{
					ID:        "acc-123",
					CompanyID: "comp-456",
					State:     valueobject.AccountStateActive,
				}
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(account, nil).Once()
				accountRepo.On("Update", mock.Anything, account).Return(nil).Once()
				uow.On("AccountRepo").Return(accountRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			accountID: "acc-123",
			unfreeze:  false,
			check: func(t *testing.T, res *response.AccountResponse, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, "FROZEN", res.State)
			},
		},
		{
			name: "Success unfreeze FROZEN account",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository) {
				account := &aggregate.CreditAccount{
					ID:        "acc-123",
					CompanyID: "comp-456",
					State:     valueobject.AccountStateFrozen,
				}
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(account, nil).Once()
				accountRepo.On("Update", mock.Anything, account).Return(nil).Once()
				uow.On("AccountRepo").Return(accountRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			accountID: "acc-123",
			unfreeze:  true,
			check: func(t *testing.T, res *response.AccountResponse, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, "ACTIVE", res.State)
			},
		},
		{
			name: "Failure - state transition invalid",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository) {
				account := &aggregate.CreditAccount{
					ID:        "acc-123",
					CompanyID: "comp-456",
					State:     valueobject.AccountStateClosed,
				}
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(account, nil).Once()
				uow.On("AccountRepo").Return(accountRepo).Once()

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.Error(t, err)
				}).Return(errors.New("invalid state transition")).Once()
			},
			accountID: "acc-123",
			unfreeze:  false,
			check: func(t *testing.T, res *response.AccountResponse, err error) {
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

			uc := usecase.NewFreezeAccountUsecase(txManager)
			res, err := uc.Execute(context.Background(), tt.accountID, tt.unfreeze)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
		})
	}
}
