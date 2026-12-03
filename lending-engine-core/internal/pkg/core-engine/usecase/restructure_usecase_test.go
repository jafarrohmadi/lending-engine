package usecase_test

import (
	"context"
	"errors"
	"testing"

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

func TestRestructureUsecase_Execute(t *testing.T) {
	mapper := integration.NewOutboxMapper(integration.DefaultMappers()...)

	tests := []struct {
		name      string
		setup     func(t *testing.T, txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository, outboxRepo *mocks.OutboxRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository) (*aggregate.CreditAccount, *bool, *int, *bool, **entity.CreditTransaction, **entity.JournalEntry)
		accountID string
		rate      string
		term      int
		feeAmt    string
		strategy  string
		feeHandling string
		check     func(t *testing.T, err error, account *aggregate.CreditAccount, accountUpdateCalled *bool, newSchedulesCreated *int, outboxEventCreated *bool, txnCreated **entity.CreditTransaction, journalCreated **entity.JournalEntry)
	}{
		{
			name: "RollbackOnFailure",
			setup: func(t *testing.T, txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository, outboxRepo *mocks.OutboxRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository) (*aggregate.CreditAccount, *bool, *int, *bool, **entity.CreditTransaction, **entity.JournalEntry) {
				account := &aggregate.CreditAccount{
					ID:                  "acc_123",
					CompanyID:           "company_123",
					State:               valueobject.AccountStateActive,
					MaxRestructureCount: 3,
					RestructureCount:    1,
					EodBalancePrincipal: "0.0000",
				}
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc_123").Return(account, nil).Once()
				scheduleRepo.On("ListByAccountID", mock.Anything, "acc_123").Return([]entity.InstallmentSchedule{}, nil).Once()

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("ScheduleRepo").Return(scheduleRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Return(func(ctx context.Context, fn func(repository.UnitOfWork) error) error {
					return fn(uow)
				}).Once()

				return account, nil, nil, nil, nil, nil
			},
			accountID: "acc_123",
			rate:      "0.1500",
			term:      6,
			feeAmt:    "",
			strategy:  "",
			feeHandling: "",
			check: func(t *testing.T, err error, account *aggregate.CreditAccount, accountUpdateCalled *bool, newSchedulesCreated *int, outboxEventCreated *bool, txnCreated **entity.CreditTransaction, journalCreated **entity.JournalEntry) {
				assert.Error(t, err)
				assert.Equal(t, 1, account.RestructureCount)
			},
		},
		{
			name: "CommitOnSuccess",
			setup: func(t *testing.T, txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository, outboxRepo *mocks.OutboxRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository) (*aggregate.CreditAccount, *bool, *int, *bool, **entity.CreditTransaction, **entity.JournalEntry) {
				account := &aggregate.CreditAccount{
					ID:                  "acc_123",
					CompanyID:           "company_123",
					State:               valueobject.AccountStateActive,
					MaxRestructureCount: 3,
					RestructureCount:    1,
					EodBalancePrincipal: "1000.0000",
					RepaymentPeriodUnit: "MONTH",
				}
				accountUpdateCalled := false
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc_123").Return(account, nil).Once()
				accountRepo.On("Update", mock.Anything, account).Return(nil).Run(func(args mock.Arguments) {
					accountUpdateCalled = true
				}).Once()

				newSchedulesCreated := 0
				scheduleRepo.On("ListByAccountID", mock.Anything, "acc_123").Return([]entity.InstallmentSchedule{
					{
						InstallmentNumber: 1,
						State:             valueobject.ScheduleStatePending,
					},
				}, nil).Once()
				scheduleRepo.On("Update", mock.Anything, mock.Anything).Return(nil)
				scheduleRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Run(func(args mock.Arguments) {
					newSchedulesCreated++
				}).Times(6)

				outboxEventCreated := false
				outboxRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Run(func(args mock.Arguments) {
					outboxEventCreated = true
				}).Once()

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("ScheduleRepo").Return(scheduleRepo)
				uow.On("OutboxRepo").Return(outboxRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Return(func(ctx context.Context, fn func(repository.UnitOfWork) error) error {
					return fn(uow)
				}).Once()

				return account, &accountUpdateCalled, &newSchedulesCreated, &outboxEventCreated, nil, nil
			},
			accountID: "acc_123",
			rate:      "0.1500",
			term:      6,
			feeAmt:    "",
			strategy:  "",
			feeHandling: "",
			check: func(t *testing.T, err error, account *aggregate.CreditAccount, accountUpdateCalled *bool, newSchedulesCreated *int, outboxEventCreated *bool, txnCreated **entity.CreditTransaction, journalCreated **entity.JournalEntry) {
				assert.NoError(t, err)
				assert.True(t, *accountUpdateCalled)
				assert.Equal(t, 6, *newSchedulesCreated)
				assert.True(t, *outboxEventCreated)
				assert.Equal(t, 2, account.RestructureCount)
			},
		},
		{
			name: "RejectIfLimitReached",
			setup: func(t *testing.T, txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository, outboxRepo *mocks.OutboxRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository) (*aggregate.CreditAccount, *bool, *int, *bool, **entity.CreditTransaction, **entity.JournalEntry) {
				account := &aggregate.CreditAccount{
					ID:                  "acc_123",
					CompanyID:           "company_123",
					State:               valueobject.AccountStateActive,
					MaxRestructureCount: 1,
					RestructureCount:    1,
					EodBalancePrincipal: "1000.0000",
					RepaymentPeriodUnit: "MONTH",
				}
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc_123").Return(account, nil).Once()
				scheduleRepo.On("ListByAccountID", mock.Anything, "acc_123").Return([]entity.InstallmentSchedule{}, nil).Once()

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("ScheduleRepo").Return(scheduleRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Return(func(ctx context.Context, fn func(repository.UnitOfWork) error) error {
					return fn(uow)
				}).Once()

				return account, nil, nil, nil, nil, nil
			},
			accountID: "acc_123",
			rate:      "0.1500",
			term:      6,
			feeAmt:    "",
			strategy:  "",
			feeHandling: "",
			check: func(t *testing.T, err error, account *aggregate.CreditAccount, accountUpdateCalled *bool, newSchedulesCreated *int, outboxEventCreated *bool, txnCreated **entity.CreditTransaction, journalCreated **entity.JournalEntry) {
				assert.Error(t, err)
				assert.True(t, errors.Is(err, aggregate.ErrMaxRestructureExceeded))
				assert.Equal(t, 1, account.RestructureCount)
			},
		},
		{
			name: "LastInstallmentAndFees",
			setup: func(t *testing.T, txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository, outboxRepo *mocks.OutboxRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository) (*aggregate.CreditAccount, *bool, *int, *bool, **entity.CreditTransaction, **entity.JournalEntry) {
				account := &aggregate.CreditAccount{
					ID:                       "acc_123",
					CompanyID:                "company_123",
					State:                    valueobject.AccountStateActive,
					MaxRestructureCount:      3,
					RestructureCount:         0,
					EodBalancePrincipal:      "1000.0000",
					RepaymentPeriodUnit:      "MONTH",
					ReamortizationStrategy:   "LAST_INSTALLMENT",
					RestructureFeeHandling:   "CAPITALIZE",
					EnableJournalEntries:     true,
					GLPrincipalPortfolioCode: "1100",
					GLFeeIncomeCode:          "4100",
				}
				accountUpdateCalled := false
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc_123").Return(account, nil).Once()
				accountRepo.On("Update", mock.Anything, account).Return(nil).Run(func(args mock.Arguments) {
					accountUpdateCalled = true
				}).Once()

				scheduleRepo.On("ListByAccountID", mock.Anything, "acc_123").Return([]entity.InstallmentSchedule{
					{
						InstallmentNumber:    1,
						State:                valueobject.ScheduleStatePaid,
						ExpectedPrincipalAmt: "180.0000",
						ExpectedInterestAmt:  "20.0000",
					},
					{
						InstallmentNumber:    2,
						State:                valueobject.ScheduleStatePending,
						ExpectedPrincipalAmt: "180.0000",
						ExpectedInterestAmt:  "20.0000",
					},
				}, nil).Once()
				scheduleRepo.On("Update", mock.Anything, mock.Anything).Return(nil)
				scheduleRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

				var txnCreated *entity.CreditTransaction
				txnRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Run(func(args mock.Arguments) {
					txnCreated = args.Get(1).(*entity.CreditTransaction)
				}).Once()

				var journalCreated *entity.JournalEntry
				journalRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Run(func(args mock.Arguments) {
					journalCreated = args.Get(1).(*entity.JournalEntry)
				}).Once()

				outboxRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("ScheduleRepo").Return(scheduleRepo)
				uow.On("TransactionRepo").Return(txnRepo)
				uow.On("JournalRepo").Return(journalRepo)
				uow.On("OutboxRepo").Return(outboxRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Return(func(ctx context.Context, fn func(repository.UnitOfWork) error) error {
					return fn(uow)
				}).Once()

				return account, &accountUpdateCalled, nil, nil, &txnCreated, &journalCreated
			},
			accountID: "acc_123",
			rate:      "0.1200",
			term:      3,
			feeAmt:    "50.0000",
			strategy:  "LAST_INSTALLMENT",
			feeHandling: "CAPITALIZE",
			check: func(t *testing.T, err error, account *aggregate.CreditAccount, accountUpdateCalled *bool, newSchedulesCreated *int, outboxEventCreated *bool, txnCreated **entity.CreditTransaction, journalCreated **entity.JournalEntry) {
				assert.NoError(t, err)
				assert.True(t, *accountUpdateCalled)
				assert.Equal(t, "1050.0000", account.EodBalancePrincipal)
				assert.NotNil(t, *txnCreated)
				assert.Equal(t, valueobject.TransactionTypeFeeCharge, (*txnCreated).TransactionType)
				assert.Equal(t, "50.0000", (*txnCreated).Amount)
				assert.NotNil(t, *journalCreated)
				assert.Len(t, (*journalCreated).Lines, 2)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			accountRepo := &mocks.AccountRepository{}
			scheduleRepo := &mocks.ScheduleRepository{}
			outboxRepo := &mocks.OutboxRepository{}
			txnRepo := &mocks.TransactionRepository{}
			journalRepo := &mocks.JournalRepository{}

			account, accountUpdateCalled, newSchedulesCreated, outboxEventCreated, txnCreated, journalCreated := tt.setup(t, txManager, uow, accountRepo, scheduleRepo, outboxRepo, txnRepo, journalRepo)
			uc := usecase.NewRestructureUsecase(txManager, mapper)
			err := uc.Execute(context.Background(), tt.accountID, tt.rate, tt.term, tt.feeAmt, tt.strategy, tt.feeHandling)
			tt.check(t, err, account, accountUpdateCalled, newSchedulesCreated, outboxEventCreated, txnCreated, journalCreated)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
			scheduleRepo.AssertExpectations(t)
			outboxRepo.AssertExpectations(t)
			txnRepo.AssertExpectations(t)
			journalRepo.AssertExpectations(t)
		})
	}
}
