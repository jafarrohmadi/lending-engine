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

func TestCreateTransactionUsecase_Execute(t *testing.T) {
	tests := []struct {
		name        string
		cmd         command.CreateTransactionCommand
		mockSetup   func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository)
		expectedErr string
	}{
		{
			name: "Success - No Journal Entry",
			cmd: command.CreateTransactionCommand{
				CompanyID:       "comp-123",
				AccountID:       "acc-456",
				EntryType:       "DEBIT",
				TransactionType: "FEE_CHARGED",
				Amount:          "500.0000",
				CurrencyCode:    "IDR",
				Description:     "Processing Fee",
			},
			mockSetup: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository) {
				account := &aggregate.CreditAccount{
					ID:           "acc-456",
					CompanyID:    "comp-123",
					CurrencyCode: "IDR",
				}
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-456").Return(account, nil).Once()
				txRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.CreditTransaction")).Return(nil).Once()
				
				uow.On("AccountRepo").Return(accountRepo).Once()
				uow.On("TransactionRepo").Return(txRepo).Once()

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).
					Run(func(args mock.Arguments) {
						fn := args.Get(1).(func(repository.UnitOfWork) error)
						err := fn(uow)
						assert.NoError(t, err)
					}).
					Return(nil).Once()
			},
			expectedErr: "",
		},
		{
			name: "Account Not Found",
			cmd: command.CreateTransactionCommand{
				CompanyID:       "comp-123",
				AccountID:       "acc-missing",
				EntryType:       "DEBIT",
				TransactionType: "FEE_CHARGED",
				Amount:          "500.0000",
				CurrencyCode:    "IDR",
				Description:     "Processing Fee",
			},
			mockSetup: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository) {
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-missing").Return(nil, nil).Once()
				uow.On("AccountRepo").Return(accountRepo).Once()

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).
					Run(func(args mock.Arguments) {
						fn := args.Get(1).(func(repository.UnitOfWork) error)
						_ = fn(uow)
					}).
					Return(errors.New("account not found")).Once()
			},
			expectedErr: "account not found",
		},
		{
			name: "Transaction Create Error",
			cmd: command.CreateTransactionCommand{
				CompanyID:       "comp-123",
				AccountID:       "acc-456",
				EntryType:       "DEBIT",
				TransactionType: "FEE_CHARGED",
				Amount:          "500.0000",
				CurrencyCode:    "IDR",
				Description:     "Processing Fee",
			},
			mockSetup: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository) {
				account := &aggregate.CreditAccount{
					ID:           "acc-456",
					CompanyID:    "comp-123",
					CurrencyCode: "IDR",
				}
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-456").Return(account, nil).Once()
				txRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.CreditTransaction")).Return(errors.New("db error")).Once()
				
				uow.On("AccountRepo").Return(accountRepo).Once()
				uow.On("TransactionRepo").Return(txRepo).Once()

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).
					Run(func(args mock.Arguments) {
						fn := args.Get(1).(func(repository.UnitOfWork) error)
						_ = fn(uow)
					}).
					Return(errors.New("failed to create transaction: db error")).Once()
			},
			expectedErr: "failed to create transaction: db error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			accountRepo := &mocks.AccountRepository{}
			txRepo := &mocks.TransactionRepository{}
			journalRepo := &mocks.JournalRepository{}

			tt.mockSetup(txManager, uow, accountRepo, txRepo, journalRepo)

			uc := usecase.NewCreateTransactionUsecase(txManager)
			txn, err := uc.Execute(context.Background(), tt.cmd)

			if tt.expectedErr != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedErr)
				assert.Nil(t, txn)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, txn)
				assert.Equal(t, tt.cmd.CompanyID, txn.CompanyID)
				assert.Equal(t, tt.cmd.AccountID, txn.AccountID)
				assert.Equal(t, tt.cmd.Amount, txn.Amount)
				assert.Equal(t, tt.cmd.CurrencyCode, txn.CurrencyCode)
				assert.Equal(t, tt.cmd.Description, txn.Description)
			}

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
			txRepo.AssertExpectations(t)
			journalRepo.AssertExpectations(t)
		})
	}
}
