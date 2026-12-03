package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crediq/core/internal/delivery/rest/request"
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

func TestDisburseLoanUsecase_Execute(t *testing.T) {
	mapper := integration.NewOutboxMapper(integration.DefaultMappers()...)

	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository, fundingRepo *mocks.FundingRepository, outboxRepo *mocks.OutboxRepository)
		accountID string
		req       request.DisburseLoanRequest
		check     func(t *testing.T, res *response.AccountResponse, err error)
	}{
		{
			name: "Success disburse loan",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository, fundingRepo *mocks.FundingRepository, outboxRepo *mocks.OutboxRepository) {
				account := &aggregate.CreditAccount{
					ID:                            "acc-123",
					CompanyID:                     "comp-456",
					UserID:                        "user-789",
					State:                         valueobject.AccountStatePending,
					CreditLimit:                   "1000.0000",
					CurrencyCode:                  "IDR",
					RepaymentStructure:            "INSTALLMENT_BASED",
					RepaymentNumberOfInstallments: 1,
					RepaymentPeriodUnit:           "MONTH",
					InterestRate:                  "0.10",
					InterestType:                  "FLAT",
					DaysInYear:                    "360",
					EnableJournalEntries:          true,
					GLCashAccountCode:             "1001",
					GLPrincipalPortfolioCode:      "1010",
				}

				fundingSources := []aggregate.FundingSource{
					{
						ID:                 "f-1",
						CompanyID:          "comp-456",
						CurrencyCode:       "IDR",
						TotalFacilityLimit: "10000.0000",
						UtilizedFacility:   "0.0000",
					},
				}

				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(account, nil).Once()
				scheduleRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				txnRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				journalRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				accountRepo.On("Update", mock.Anything, account).Return(nil).Once()
				outboxRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()

				fundingRepo.On("ListSourcesByCompanyAndCurrency", mock.Anything, "comp-456", "IDR").Return(fundingSources, nil).Once()
				fundingRepo.On("ListAllocationsByAccountID", mock.Anything, "acc-123").Return([]entity.FundingAllocation(nil), nil).Once()
				fundingRepo.On("CreateAllocation", mock.Anything, mock.Anything).Return(nil).Once()
				fundingRepo.On("UpdateSource", mock.Anything, mock.Anything).Return(nil).Once()

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("ScheduleRepo").Return(scheduleRepo)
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
			req:       request.DisburseLoanRequest{},
			check: func(t *testing.T, res *response.AccountResponse, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, "ACTIVE", res.State)
			},
		},
		{
			name: "Failure - account not found",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository, fundingRepo *mocks.FundingRepository, outboxRepo *mocks.OutboxRepository) {
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(nil, errors.New("not found")).Once()
				uow.On("AccountRepo").Return(accountRepo).Once()

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.Error(t, err)
				}).Return(errors.New("not found")).Once()
			},
			accountID: "acc-123",
			req:       request.DisburseLoanRequest{},
			check: func(t *testing.T, res *response.AccountResponse, err error) {
				assert.Error(t, err)
				assert.Nil(t, res)
			},
		},
		{
			name: "Failure - already active",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository, fundingRepo *mocks.FundingRepository, outboxRepo *mocks.OutboxRepository) {
				account := &aggregate.CreditAccount{
					ID:    "acc-123",
					State: valueobject.AccountStateActive,
				}
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(account, nil).Once()
				uow.On("AccountRepo").Return(accountRepo).Once()

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.Error(t, err)
				}).Return(errors.New("cannot disburse")).Once()
			},
			accountID: "acc-123",
			req:       request.DisburseLoanRequest{},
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
			scheduleRepo := &mocks.ScheduleRepository{}
			txnRepo := &mocks.TransactionRepository{}
			journalRepo := &mocks.JournalRepository{}
			fundingRepo := &mocks.FundingRepository{}
			outboxRepo := &mocks.OutboxRepository{}

			tt.setupMocks(txManager, uow, accountRepo, scheduleRepo, txnRepo, journalRepo, fundingRepo, outboxRepo)

			uc := usecase.NewDisburseLoanUsecase(txManager, mapper)
			res, err := uc.Execute(context.Background(), tt.accountID, tt.req)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
			scheduleRepo.AssertExpectations(t)
			txnRepo.AssertExpectations(t)
			journalRepo.AssertExpectations(t)
			fundingRepo.AssertExpectations(t)
			outboxRepo.AssertExpectations(t)
		})
	}
}
