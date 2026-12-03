package usecase_test

import (
	"context"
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

func TestEarlySettlementUsecase_GetQuote(t *testing.T) {
	mapper := integration.NewOutboxMapper(integration.DefaultMappers()...)

	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository)
		accountID string
		check     func(t *testing.T, res *usecase.EarlySettlementQuoteResponse, err error)
	}{
		{
			name: "GetQuote - Success",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository) {
				account := &aggregate.CreditAccount{
					ID:                  "acc-123",
					CompanyID:           "comp-456",
					State:               valueobject.AccountStateActive,
					InterestType:        "FLAT",
					EodBalancePrincipal: "1000.0000",
					DueInterest:         "100.0000",
				}
				schedules := []entity.InstallmentSchedule{
					{
						ID:              "sched-1",
						State:           valueobject.ScheduleStatePending,
						DuePrincipalAmt: "1000.0000",
						DueInterestAmt:  "100.0000",
					},
				}
				accountRepo.On("GetByID", mock.Anything, "acc-123").Return(account, nil).Once()
				scheduleRepo.On("ListByAccountID", mock.Anything, "acc-123").Return(schedules, nil).Once()

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("ScheduleRepo").Return(scheduleRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			accountID: "acc-123",
			check: func(t *testing.T, res *usecase.EarlySettlementQuoteResponse, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, "1000.0000", res.PrincipalOutstanding)
				assert.Equal(t, "100.0000", res.InterestOutstanding)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			accountRepo := &mocks.AccountRepository{}
			scheduleRepo := &mocks.ScheduleRepository{}

			tt.setupMocks(txManager, uow, accountRepo, scheduleRepo)

			uc := usecase.NewEarlySettlementUsecase(txManager, mapper)
			res, err := uc.GetQuote(context.Background(), tt.accountID)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
			scheduleRepo.AssertExpectations(t)
		})
	}
}

func TestEarlySettlementUsecase_Execute(t *testing.T) {
	mapper := integration.NewOutboxMapper(integration.DefaultMappers()...)

	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository, paymentRepo *mocks.PaymentRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository, fundingRepo *mocks.FundingRepository, outboxRepo *mocks.OutboxRepository, account *aggregate.CreditAccount)
		accountID string
		companyID string
		check     func(t *testing.T, err error, account *aggregate.CreditAccount)
	}{
		{
			name: "Execute - Success",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository, paymentRepo *mocks.PaymentRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository, fundingRepo *mocks.FundingRepository, outboxRepo *mocks.OutboxRepository, account *aggregate.CreditAccount) {
				schedules := []entity.InstallmentSchedule{
					{
						ID:              "sched-1",
						State:           valueobject.ScheduleStatePending,
						DuePrincipalAmt: "1000.0000",
						DueInterestAmt:  "100.0000",
					},
				}
				fundingSources := []aggregate.FundingSource{
					{
						ID:                 "f-1",
						CompanyID:          "comp-456",
						CurrencyCode:       "IDR",
						TotalFacilityLimit: "10000.0000",
						UtilizedFacility:   "1000.0000",
					},
				}
				fundingAllocs := []entity.FundingAllocation{
					{
						ID:                   "alloc-1",
						FundingSourceID:      "f-1",
						AllocatedAmount:      "1000.0000",
						AllocationPercentage: "1.0000",
					},
				}

				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(account, nil).Once()
				scheduleRepo.On("ListByAccountID", mock.Anything, "acc-123").Return(schedules, nil).Once()
				paymentRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				txnRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Times(2)
				journalRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Times(2)
				scheduleRepo.On("Update", mock.Anything, mock.Anything).Return(nil).Once()
				accountRepo.On("Update", mock.Anything, account).Return(nil).Once()
				outboxRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Times(2)

				fundingRepo.On("ListAllocationsByAccountID", mock.Anything, "acc-123").Return(fundingAllocs, nil).Once()
				fundingRepo.On("UpdateAllocation", mock.Anything, mock.Anything).Return(nil).Once()
				fundingRepo.On("GetSourceByID", mock.Anything, "f-1").Return(&fundingSources[0], nil).Once()
				fundingRepo.On("UpdateSource", mock.Anything, mock.Anything).Return(nil).Once()

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("ScheduleRepo").Return(scheduleRepo)
				uow.On("PaymentRepo").Return(paymentRepo)
				uow.On("TransactionRepo").Return(txnRepo)
				uow.On("JournalRepo").Return(journalRepo)
				uow.On("FundingRepo").Return(fundingRepo)
				uow.On("OutboxRepo").Return(outboxRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			accountID: "acc-123",
			companyID: "comp-456",
			check: func(t *testing.T, err error, account *aggregate.CreditAccount) {
				assert.NoError(t, err)
				assert.Equal(t, valueobject.AccountStateClosed, account.State)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			accountRepo := &mocks.AccountRepository{}
			scheduleRepo := &mocks.ScheduleRepository{}
			paymentRepo := &mocks.PaymentRepository{}
			txnRepo := &mocks.TransactionRepository{}
			journalRepo := &mocks.JournalRepository{}
			fundingRepo := &mocks.FundingRepository{}
			outboxRepo := &mocks.OutboxRepository{}

			account := &aggregate.CreditAccount{
				ID:                       "acc-123",
				CompanyID:                "comp-456",
				State:                    valueobject.AccountStateActive,
				InterestType:             "FLAT",
				CurrencyCode:             "IDR",
				EodBalancePrincipal:      "1000.0000",
				DueInterest:              "100.0000",
				EnableJournalEntries:     true,
				GLCashAccountCode:        "1001",
				GLPrincipalPortfolioCode: "1010",
				GLInterestReceivableCode: "1020",
				GLInterestIncomeCode:     "4000",
			}

			tt.setupMocks(txManager, uow, accountRepo, scheduleRepo, paymentRepo, txnRepo, journalRepo, fundingRepo, outboxRepo, account)

			uc := usecase.NewEarlySettlementUsecase(txManager, mapper)
			err := uc.Execute(context.Background(), tt.accountID, tt.companyID, "idempotency-key", "VA", "VA_BCA", "ref-123")

			tt.check(t, err, account)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
			scheduleRepo.AssertExpectations(t)
			paymentRepo.AssertExpectations(t)
			txnRepo.AssertExpectations(t)
			journalRepo.AssertExpectations(t)
			fundingRepo.AssertExpectations(t)
			outboxRepo.AssertExpectations(t)
		})
	}
}
