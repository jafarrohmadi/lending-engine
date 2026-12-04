package usecase_test

import (
	"context"
	"errors"
	"github.com/crediq/core/pkg/contextdecorator"
	"testing"
	"time"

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

func TestCalculateEODUsecase_Execute(t *testing.T) {
	mapper := integration.NewOutboxMapper(integration.DefaultMappers()...)
	now := time.Date(2026, 7, 8, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txnRepo *mocks.TransactionRepository, scheduleRepo *mocks.ScheduleRepository, outboxRepo *mocks.OutboxRepository)
		check      func(t *testing.T, err error)
	}{
		{
			name: "Execute - Success runs for all active accounts",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txnRepo *mocks.TransactionRepository, scheduleRepo *mocks.ScheduleRepository, outboxRepo *mocks.OutboxRepository) {
				accounts := []aggregate.CreditAccount{
					{
						ID:                  "acc-123",
						CompanyID:           "comp-456",
						State:               valueobject.AccountStateActive,
						RepaymentStructure:  "INSTALLMENT_BASED",
						CurrencyCode:        "IDR",
						EodBalancePrincipal: "1000.0000",
					},
				}
				schedules := []entity.InstallmentSchedule{
					{
						ID:              "sched-1",
						State:           valueobject.ScheduleStatePending,
						DuePrincipalAmt: "1000.0000",
						DueDate:         now.AddDate(0, 0, -1),
					},
				}

				accountRepo.On("ListActiveAccounts", mock.Anything).Return(accounts, nil).Once()
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(&accounts[0], nil).Once()
				txnRepo.On("ListByAccountID", mock.Anything, "acc-123").Return([]entity.CreditTransaction(nil), nil).Once()
				scheduleRepo.On("ListByAccountID", mock.Anything, "acc-123").Return(schedules, nil).Once()
				scheduleRepo.On("Update", mock.Anything, mock.Anything).Return(nil).Once()
				accountRepo.On("Update", mock.Anything, &accounts[0]).Return(nil).Once()
				outboxRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("TransactionRepo").Return(txnRepo)
				uow.On("ScheduleRepo").Return(scheduleRepo)
				uow.On("OutboxRepo").Return(outboxRepo)

				txManager.On("ReadOnlyUOW").Return(uow).Once()
				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			check: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			accountRepo := &mocks.AccountRepository{}
			txnRepo := &mocks.TransactionRepository{}
			scheduleRepo := &mocks.ScheduleRepository{}
			outboxRepo := &mocks.OutboxRepository{}

			tt.setupMocks(txManager, uow, accountRepo, txnRepo, scheduleRepo, outboxRepo)

			uc := usecase.NewCalculateEODUsecase(txManager, mapper)
			err := uc.Execute(context.Background(), now)

			tt.check(t, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
			txnRepo.AssertExpectations(t)
			scheduleRepo.AssertExpectations(t)
			outboxRepo.AssertExpectations(t)
		})
	}
}

func TestCalculateEODUsecase_ExecuteForAccount(t *testing.T) {
	mapper := integration.NewOutboxMapper(integration.DefaultMappers()...)
	now := time.Date(2026, 7, 8, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txnRepo *mocks.TransactionRepository, statementRepo *mocks.BillingStatementRepository, outboxRepo *mocks.OutboxRepository, account *aggregate.CreditAccount)
		accountID  string
		check      func(t *testing.T, err error)
	}{
		{
			name: "ExecuteForAccount - Statement-based Success",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txnRepo *mocks.TransactionRepository, statementRepo *mocks.BillingStatementRepository, outboxRepo *mocks.OutboxRepository, account *aggregate.CreditAccount) {
				statements := []entity.BillingStatement{}

				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(account, nil).Once()
				txnRepo.On("ListByAccountID", mock.Anything, "acc-123").Return([]entity.CreditTransaction(nil), nil).Once()
				statementRepo.On("ListByAccountID", mock.Anything, "acc-123").Return(statements, nil).Once()
				statementRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				statementRepo.On("Update", mock.Anything, mock.Anything).Return(nil).Once()
				accountRepo.On("Update", mock.Anything, account).Return(nil).Once()
				outboxRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("TransactionRepo").Return(txnRepo)
				uow.On("StatementRepo").Return(statementRepo)
				uow.On("OutboxRepo").Return(outboxRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			accountID: "acc-123",
			check: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			accountRepo := &mocks.AccountRepository{}
			txnRepo := &mocks.TransactionRepository{}
			statementRepo := &mocks.BillingStatementRepository{}
			outboxRepo := &mocks.OutboxRepository{}

			account := &aggregate.CreditAccount{
				ID:                  "acc-123",
				CompanyID:           "comp-456",
				State:               valueobject.AccountStateActive,
				RepaymentStructure:  "STATEMENT_BASED",
				BillingCycleDate:    8,
				CurrencyCode:        "IDR",
				EodBalancePrincipal: "1000.0000",
			}

			tt.setupMocks(txManager, uow, accountRepo, txnRepo, statementRepo, outboxRepo, account)

			uc := usecase.NewCalculateEODUsecase(txManager, mapper)
			err := uc.ExecuteForAccount(context.Background(), tt.accountID, now)

			tt.check(t, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
			txnRepo.AssertExpectations(t)
			statementRepo.AssertExpectations(t)
			outboxRepo.AssertExpectations(t)
		})
	}
}

// fakeTxManager runs the closure against the given unit of work and returns its error, like the
// real transaction manager does.
type fakeTxManager struct{ uow repository.UnitOfWork }

func (f fakeTxManager) ExecuteInTx(_ context.Context, fn func(repository.UnitOfWork) error) error {
	return fn(f.uow)
}
func (f fakeTxManager) ReadOnlyUOW() repository.UnitOfWork { return f.uow }

// One account failing must not stop the rest, and the failure must be reported.
func TestCalculateEODUsecase_Execute_ContinuesPastFailedAccounts(t *testing.T) {
	mapper := integration.NewOutboxMapper(integration.DefaultMappers()...)
	now := time.Date(2026, 7, 8, 10, 0, 0, 0, time.UTC)

	accounts := []aggregate.CreditAccount{
		{ID: "acc-bad", CompanyID: "comp-1"},
		{ID: "acc-ok-1", CompanyID: "comp-1"},
		{ID: "acc-ok-2", CompanyID: "comp-2"},
	}
	uow, accountRepo := &mocks.UnitOfWork{}, &mocks.AccountRepository{}
	accountRepo.On("ListActiveAccounts", mock.Anything).Return(accounts, nil)
	uow.On("AccountRepo").Return(accountRepo)

	var attempted, tenants []string
	accountRepo.On("GetByIDForUpdate", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		attempted = append(attempted, args.String(1))
		tenants = append(tenants, contextdecorator.NewContextDecorator().GetCompanyIDCtx(args.Get(0).(context.Context)))
	}).Return((*aggregate.CreditAccount)(nil), errors.New("row is locked"))

	err := usecase.NewCalculateEODUsecase(fakeTxManager{uow}, mapper).Execute(context.Background(), now)

	var batch *usecase.EODBatchError
	assert.ErrorAs(t, err, &batch)
	assert.Equal(t, []string{"acc-bad", "acc-ok-1", "acc-ok-2"}, attempted, "every account was attempted")
	assert.Equal(t, []string{"comp-1", "comp-1", "comp-2"}, tenants, "each account ran inside its own company")
	assert.Equal(t, 3, batch.Total)
	assert.Len(t, batch.Failures, 3)
	assert.Equal(t, 0, batch.Succeeded())
}
