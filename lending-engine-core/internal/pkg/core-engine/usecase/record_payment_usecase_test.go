package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/application/command"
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

func TestRecordPaymentUsecase_Execute(t *testing.T) {
	mapper := integration.NewOutboxMapper(integration.DefaultMappers()...)

	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository, statementRepo *mocks.BillingStatementRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository, paymentRepo *mocks.PaymentRepository, fundingRepo *mocks.FundingRepository, outboxRepo *mocks.OutboxRepository)
		accountID string
		cmd       command.RecordPaymentCommand
		check     func(t *testing.T, res *aggregate.CreditAccount, err error)
	}{
		{
			name: "Success Installment-based Payment",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository, statementRepo *mocks.BillingStatementRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository, paymentRepo *mocks.PaymentRepository, fundingRepo *mocks.FundingRepository, outboxRepo *mocks.OutboxRepository) {
				account := &aggregate.CreditAccount{
					ID:                       "acc-123",
					CompanyID:                "comp-456",
					State:                    valueobject.AccountStateActive,
					RepaymentStructure:      "INSTALLMENT_BASED",
					CurrencyCode:             "IDR",
					EnableJournalEntries:     true,
					GLCashAccountCode:        "1001",
					GLPrincipalPortfolioCode: "1010",
				}
				schedules := []entity.InstallmentSchedule{
					{
						ID:              "sched-1",
						State:           valueobject.ScheduleStatePending,
						DuePrincipalAmt: "500.0000",
					},
				}
				fundingSources := []aggregate.FundingSource{
					{
						ID:                 "f-1",
						CompanyID:          "comp-456",
						CurrencyCode:       "IDR",
						TotalFacilityLimit: "10000.0000",
						UtilizedFacility:   "500.0000",
					},
				}
				fundingAllocs := []entity.FundingAllocation{
					{
						ID:                   "alloc-1",
						FundingSourceID:      "f-1",
						AllocatedAmount:      "500.0000",
						AllocationPercentage: "1.0000",
					},
				}

				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(account, nil).Once()
				scheduleRepo.On("ListByAccountID", mock.Anything, "acc-123").Return(schedules, nil).Once()
				scheduleRepo.On("Update", mock.Anything, mock.Anything).Return(nil).Once()
				txnRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				journalRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				paymentRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				accountRepo.On("Update", mock.Anything, account).Return(nil).Once()
				outboxRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()

				fundingRepo.On("ListAllocationsByAccountID", mock.Anything, "acc-123").Return(fundingAllocs, nil).Once()
				fundingRepo.On("UpdateAllocation", mock.Anything, mock.Anything).Return(nil).Once()
				fundingRepo.On("GetSourceByID", mock.Anything, "f-1").Return(&fundingSources[0], nil).Once()
				fundingRepo.On("UpdateSource", mock.Anything, mock.Anything).Return(nil).Once()

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("ScheduleRepo").Return(scheduleRepo)
				uow.On("TransactionRepo").Return(txnRepo)
				uow.On("JournalRepo").Return(journalRepo)
				uow.On("PaymentRepo").Return(paymentRepo)
				uow.On("FundingRepo").Return(fundingRepo)
				uow.On("OutboxRepo").Return(outboxRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			accountID: "acc-123",
			cmd: command.RecordPaymentCommand{
				CompanyID:         "comp-456",
				Amount:            "200.0000",
				CurrencyCode:      "IDR",
				IdempotencyKey:    "idem-123",
				PaymentMethod:     "VA",
				PaymentChannel:    "VA_BCA",
				ExternalReference: "ref-123",
			},
			check: func(t *testing.T, res *aggregate.CreditAccount, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, res)
			},
		},
		{
			name: "Success Statement-based Payment",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository, statementRepo *mocks.BillingStatementRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository, paymentRepo *mocks.PaymentRepository, fundingRepo *mocks.FundingRepository, outboxRepo *mocks.OutboxRepository) {
				account := &aggregate.CreditAccount{
					ID:                       "acc-123",
					CompanyID:                "comp-456",
					State:                    valueobject.AccountStateActive,
					RepaymentStructure:      "STATEMENT_BASED",
					CurrencyCode:             "IDR",
					EnableJournalEntries:     true,
					GLCashAccountCode:        "1001",
					GLPrincipalPortfolioCode: "1010",
				}
				statements := []entity.BillingStatement{
					{
						ID:              "stmt-1",
						State:           valueobject.StatementStateIssued,
						DuePrincipalAmt: "500.0000",
					},
				}
				fundingSources := []aggregate.FundingSource{
					{
						ID:                 "f-1",
						CompanyID:          "comp-456",
						CurrencyCode:       "IDR",
						TotalFacilityLimit: "10000.0000",
						UtilizedFacility:   "500.0000",
					},
				}
				fundingAllocs := []entity.FundingAllocation{
					{
						ID:                   "alloc-1",
						FundingSourceID:      "f-1",
						AllocatedAmount:      "500.0000",
						AllocationPercentage: "1.0000",
					},
				}

				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(account, nil).Once()
				statementRepo.On("ListByAccountID", mock.Anything, "acc-123").Return(statements, nil).Once()
				statementRepo.On("Update", mock.Anything, mock.Anything).Return(nil).Once()
				txnRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				journalRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				paymentRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				accountRepo.On("Update", mock.Anything, account).Return(nil).Once()
				outboxRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()

				fundingRepo.On("ListAllocationsByAccountID", mock.Anything, "acc-123").Return(fundingAllocs, nil).Once()
				fundingRepo.On("UpdateAllocation", mock.Anything, mock.Anything).Return(nil).Once()
				fundingRepo.On("GetSourceByID", mock.Anything, "f-1").Return(&fundingSources[0], nil).Once()
				fundingRepo.On("UpdateSource", mock.Anything, mock.Anything).Return(nil).Once()

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("StatementRepo").Return(statementRepo)
				uow.On("TransactionRepo").Return(txnRepo)
				uow.On("JournalRepo").Return(journalRepo)
				uow.On("PaymentRepo").Return(paymentRepo)
				uow.On("FundingRepo").Return(fundingRepo)
				uow.On("OutboxRepo").Return(outboxRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			accountID: "acc-123",
			cmd: command.RecordPaymentCommand{
				CompanyID:         "comp-456",
				Amount:            "200.0000",
				CurrencyCode:      "IDR",
				IdempotencyKey:    "idem-123",
				PaymentMethod:     "VA",
				PaymentChannel:    "VA_BCA",
				ExternalReference: "ref-123",
			},
			check: func(t *testing.T, res *aggregate.CreditAccount, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, res)
			},
		},
		{
			name: "Failure - invalid payment amount",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository, statementRepo *mocks.BillingStatementRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository, paymentRepo *mocks.PaymentRepository, fundingRepo *mocks.FundingRepository, outboxRepo *mocks.OutboxRepository) {
				account := &aggregate.CreditAccount{
					ID: "acc-123",
				}
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(account, nil).Once()
				uow.On("AccountRepo").Return(accountRepo).Once()

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.Error(t, err)
				}).Return(errors.New("invalid payment amount")).Once()
			},
			accountID: "acc-123",
			cmd: command.RecordPaymentCommand{
				Amount: "0.0000",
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
			accountRepo := &mocks.AccountRepository{}
			scheduleRepo := &mocks.ScheduleRepository{}
			statementRepo := &mocks.BillingStatementRepository{}
			txnRepo := &mocks.TransactionRepository{}
			journalRepo := &mocks.JournalRepository{}
			paymentRepo := &mocks.PaymentRepository{}
			fundingRepo := &mocks.FundingRepository{}
			outboxRepo := &mocks.OutboxRepository{}

			tt.setupMocks(txManager, uow, accountRepo, scheduleRepo, statementRepo, txnRepo, journalRepo, paymentRepo, fundingRepo, outboxRepo)

			uc := usecase.NewRecordPaymentUsecase(txManager, mapper)
			res, err := uc.Execute(context.Background(), tt.accountID, tt.cmd)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
			scheduleRepo.AssertExpectations(t)
			statementRepo.AssertExpectations(t)
			txnRepo.AssertExpectations(t)
			journalRepo.AssertExpectations(t)
			paymentRepo.AssertExpectations(t)
			fundingRepo.AssertExpectations(t)
			outboxRepo.AssertExpectations(t)
		})
	}
}
