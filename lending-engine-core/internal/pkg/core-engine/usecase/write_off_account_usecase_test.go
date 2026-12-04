package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/application/integration"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/internal/pkg/core-engine/repository/mocks"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestWriteOffAccountUsecase_Execute(t *testing.T) {
	mapper := integration.NewOutboxMapper(integration.DefaultMappers()...)

	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository, outboxRepo *mocks.OutboxRepository)
		accountID string
		check     func(t *testing.T, res *response.AccountResponse, err error)
	}{
		{
			name: "Success write off DEFAULT account",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository, outboxRepo *mocks.OutboxRepository) {
				account := &aggregate.CreditAccount{
					ID:                       "acc-123",
					CompanyID:                "comp-456",
					State:                    valueobject.AccountStateDefault,
					DuePrincipal:             "1000.0000",
					EodBalancePrincipal:      "1000.0000",
					CurrencyCode:             "IDR",
					EnableJournalEntries:     true,
					GLBadDebtExpenseCode:     "5000",
					GLPrincipalPortfolioCode: "1010",
				}
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(account, nil).Once()
				scheduleRepo := &mocks.ScheduleRepository{}
				scheduleRepo.On("ListByAccountID", mock.Anything, "acc-123").Return([]entity.InstallmentSchedule(nil), nil).Once()
				uow.On("ScheduleRepo").Return(scheduleRepo)
				txnRepo.On("ListByAccountID", mock.Anything, "acc-123").Return([]entity.CreditTransaction(nil), nil).Once()
				txnRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				journalRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				accountRepo.On("Update", mock.Anything, account).Return(nil).Once()
				outboxRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Times(2)

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("TransactionRepo").Return(txnRepo)
				uow.On("JournalRepo").Return(journalRepo)
				uow.On("OutboxRepo").Return(outboxRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			accountID: "acc-123",
			check: func(t *testing.T, res *response.AccountResponse, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, "WRITE_OFF", res.State)
			},
		},
		{
			name: "Failure - account not found",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository, outboxRepo *mocks.OutboxRepository) {
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(nil, errors.New("not found")).Once()
				uow.On("AccountRepo").Return(accountRepo).Once()

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.Error(t, err)
				}).Return(errors.New("not found")).Once()
			},
			accountID: "acc-123",
			check: func(t *testing.T, res *response.AccountResponse, err error) {
				assert.Error(t, err)
				assert.Nil(t, res)
			},
		},
		{
			name: "Failure - account state invalid for write off",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository, outboxRepo *mocks.OutboxRepository) {
				account := &aggregate.CreditAccount{
					ID:        "acc-123",
					CompanyID: "comp-456",
					State:     valueobject.AccountStateActive,
				}
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(account, nil).Once()
				uow.On("AccountRepo").Return(accountRepo).Once()

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.Error(t, err)
				}).Return(errors.New("invalid state")).Once()
			},
			accountID: "acc-123",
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
			txnRepo := &mocks.TransactionRepository{}
			journalRepo := &mocks.JournalRepository{}
			outboxRepo := &mocks.OutboxRepository{}

			tt.setupMocks(txManager, uow, accountRepo, txnRepo, journalRepo, outboxRepo)

			uc := usecase.NewWriteOffAccountUsecase(txManager, mapper)
			res, err := uc.Execute(context.Background(), tt.accountID)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
			txnRepo.AssertExpectations(t)
			journalRepo.AssertExpectations(t)
			outboxRepo.AssertExpectations(t)
		})
	}
}
