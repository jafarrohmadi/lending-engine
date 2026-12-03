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

func TestDrawdownUsecase_Authorize(t *testing.T) {
	mapper := integration.NewOutboxMapper(integration.DefaultMappers()...)

	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, outboxRepo *mocks.OutboxRepository)
		accountID string
		amount    float64
		check     func(t *testing.T, drawdownID string, err error)
	}{
		{
			name: "Authorize - Success",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, outboxRepo *mocks.OutboxRepository) {
				account := &aggregate.CreditAccount{
					ID:                  "acc-123",
					CompanyID:           "comp-456",
					State:               valueobject.AccountStateActive,
					CreditLimit:         "10000.0000",
					EodBalancePrincipal: "2000.0000",
					ReservedAmount:      "0.0000",
				}
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(account, nil).Once()
				accountRepo.On("Update", mock.Anything, account).Return(nil).Once()
				outboxRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("OutboxRepo").Return(outboxRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			accountID: "acc-123",
			amount:    1000.0,
			check: func(t *testing.T, drawdownID string, err error) {
				assert.NoError(t, err)
				assert.NotEmpty(t, drawdownID)
			},
		},
		{
			name: "Authorize - Failure (insufficient limit)",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, outboxRepo *mocks.OutboxRepository) {
				account := &aggregate.CreditAccount{
					ID:                  "acc-123",
					CompanyID:           "comp-456",
					State:               valueobject.AccountStateActive,
					CreditLimit:         "1000.0000",
					EodBalancePrincipal: "900.0000",
					ReservedAmount:      "50.0000",
				}
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(account, nil).Once()
				uow.On("AccountRepo").Return(accountRepo).Once()

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.Error(t, err)
				}).Return(errors.New("insufficient available limit")).Once()
			},
			accountID: "acc-123",
			amount:    100.0,
			check: func(t *testing.T, drawdownID string, err error) {
				assert.Error(t, err)
				assert.Empty(t, drawdownID)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			accountRepo := &mocks.AccountRepository{}
			outboxRepo := &mocks.OutboxRepository{}

			tt.setupMocks(txManager, uow, accountRepo, outboxRepo)

			uc := usecase.NewDrawdownUsecase(txManager, mapper)
			drawdownID, err := uc.Authorize(context.Background(), tt.accountID, tt.amount)

			tt.check(t, drawdownID, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
			outboxRepo.AssertExpectations(t)
		})
	}
}

func TestDrawdownUsecase_Settle(t *testing.T) {
	mapper := integration.NewOutboxMapper(integration.DefaultMappers()...)

	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository, fundingRepo *mocks.FundingRepository, outboxRepo *mocks.OutboxRepository)
		accountID string
		drawdownID string
		amount    float64
		check     func(t *testing.T, err error)
	}{
		{
			name: "Settle - Success",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, txnRepo *mocks.TransactionRepository, journalRepo *mocks.JournalRepository, fundingRepo *mocks.FundingRepository, outboxRepo *mocks.OutboxRepository) {
				account := &aggregate.CreditAccount{
					ID:                       "acc-123",
					CompanyID:                "comp-456",
					State:                    valueobject.AccountStateActive,
					CreditLimit:              "10000.0000",
					EodBalancePrincipal:      "2000.0000",
					ReservedAmount:           "1000.0000",
					CurrencyCode:             "IDR",
					EnableJournalEntries:     true,
					GLCashAccountCode:        "1001",
					GLPrincipalPortfolioCode: "1010",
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
				txnRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				journalRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				accountRepo.On("Update", mock.Anything, account).Return(nil).Once()
				outboxRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()

				fundingRepo.On("ListSourcesByCompanyAndCurrency", mock.Anything, "comp-456", "IDR").Return(fundingSources, nil).Once()
				fundingRepo.On("ListAllocationsByAccountID", mock.Anything, "acc-123").Return([]entity.FundingAllocation(nil), nil).Once()
				fundingRepo.On("CreateAllocation", mock.Anything, mock.Anything).Return(nil).Once()
				fundingRepo.On("UpdateSource", mock.Anything, mock.Anything).Return(nil).Once()

				uow.On("AccountRepo").Return(accountRepo)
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
			drawdownID: "dd-123",
			amount:    1000.0,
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
			journalRepo := &mocks.JournalRepository{}
			fundingRepo := &mocks.FundingRepository{}
			outboxRepo := &mocks.OutboxRepository{}

			tt.setupMocks(txManager, uow, accountRepo, txnRepo, journalRepo, fundingRepo, outboxRepo)

			uc := usecase.NewDrawdownUsecase(txManager, mapper)
			err := uc.Settle(context.Background(), tt.accountID, tt.drawdownID, tt.amount)

			tt.check(t, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
			txnRepo.AssertExpectations(t)
			journalRepo.AssertExpectations(t)
			fundingRepo.AssertExpectations(t)
			outboxRepo.AssertExpectations(t)
		})
	}
}
