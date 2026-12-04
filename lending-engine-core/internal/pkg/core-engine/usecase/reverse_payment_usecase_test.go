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

func TestReversePaymentUsecase_Execute(t *testing.T) {
	mapper := integration.NewOutboxMapper(integration.DefaultMappers()...)

	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, paymentRepo *mocks.PaymentRepository, accountRepo *mocks.AccountRepository, txnRepo *mocks.TransactionRepository, scheduleRepo *mocks.ScheduleRepository, journalRepo *mocks.JournalRepository, fundingRepo *mocks.FundingRepository, outboxRepo *mocks.OutboxRepository, payment *aggregate.Payment)
		paymentID string
		check     func(t *testing.T, err error, payment *aggregate.Payment)
	}{
		{
			name: "Success Installment Reversal",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, paymentRepo *mocks.PaymentRepository, accountRepo *mocks.AccountRepository, txnRepo *mocks.TransactionRepository, scheduleRepo *mocks.ScheduleRepository, journalRepo *mocks.JournalRepository, fundingRepo *mocks.FundingRepository, outboxRepo *mocks.OutboxRepository, payment *aggregate.Payment) {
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
				txns := []entity.CreditTransaction{
					{
						ID:              "txn-1",
						TransactionType: valueobject.TransactionTypeRepaymentPrincipal,
						Amount:          "200.0000",
						ScheduleID:      strPtr("sched-1"),
					},
				}
				schedules := []entity.InstallmentSchedule{
					{
						ID:                 "sched-1",
						State:              valueobject.ScheduleStatePaid,
						PaidPrincipalAmt:   "200.0000",
						ExpectedPrincipalAmt: "200.0000",
					},
				}
				fundingSources := []aggregate.FundingSource{
					{
						ID:                 "f-1",
						CompanyID:          "comp-456",
						CurrencyCode:       "IDR",
						TotalFacilityLimit: "10000.0000",
						UtilizedFacility:   "300.0000",
					},
				}
				fundingAllocs := []entity.FundingAllocation{
					{
						ID:                   "alloc-1",
						FundingSourceID:      "f-1",
						AllocatedAmount:      "300.0000",
						AllocationPercentage: "1.0000",
					},
				}

				paymentRepo.On("GetByIDForUpdate", mock.Anything, "pay-123").Return(payment, nil).Once()
				accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(account, nil).Once()
				txnRepo.On("ListByPaymentID", mock.Anything, "pay-123").Return(txns, nil).Once()
				scheduleRepo.On("ListByAccountID", mock.Anything, "acc-123").Return(schedules, nil).Once()
				scheduleRepo.On("Update", mock.Anything, mock.Anything).Return(nil).Once()
				txnRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				journalRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				paymentRepo.On("Update", mock.Anything, payment).Return(nil).Once()
				accountRepo.On("Update", mock.Anything, account).Return(nil).Once()
				outboxRepo.On("Create", mock.Anything, mock.Anything).Return(nil) // PaymentReversed, plus AccountInArrears now that the schedule is really unwound

				fundingRepo.On("ListAllocationsByAccountID", mock.Anything, "acc-123").Return(fundingAllocs, nil).Once()
				fundingRepo.On("UpdateAllocation", mock.Anything, mock.Anything).Return(nil).Once()
				fundingRepo.On("GetSourceByID", mock.Anything, "f-1").Return(&fundingSources[0], nil).Once()
				fundingRepo.On("UpdateSource", mock.Anything, mock.Anything).Return(nil).Once()

				uow.On("PaymentRepo").Return(paymentRepo)
				uow.On("AccountRepo").Return(accountRepo)
				uow.On("TransactionRepo").Return(txnRepo)
				uow.On("ScheduleRepo").Return(scheduleRepo)
				uow.On("JournalRepo").Return(journalRepo)
				uow.On("FundingRepo").Return(fundingRepo)
				uow.On("OutboxRepo").Return(outboxRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			paymentID: "pay-123",
			check: func(t *testing.T, err error, payment *aggregate.Payment) {
				assert.NoError(t, err)
				assert.Equal(t, valueobject.PaymentStatusReversed, payment.Status)
			},
		},
		{
			name: "Failure - Payment wrong status",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, paymentRepo *mocks.PaymentRepository, accountRepo *mocks.AccountRepository, txnRepo *mocks.TransactionRepository, scheduleRepo *mocks.ScheduleRepository, journalRepo *mocks.JournalRepository, fundingRepo *mocks.FundingRepository, outboxRepo *mocks.OutboxRepository, payment *aggregate.Payment) {
				paymentRepo.On("GetByIDForUpdate", mock.Anything, "pay-123").Return(payment, nil).Once()
				uow.On("PaymentRepo").Return(paymentRepo).Once()

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.Error(t, err)
				}).Return(errors.New("cannot be reversed")).Once()
			},
			paymentID: "pay-123",
			check: func(t *testing.T, err error, payment *aggregate.Payment) {
				assert.Error(t, err)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			paymentRepo := &mocks.PaymentRepository{}
			accountRepo := &mocks.AccountRepository{}
			txnRepo := &mocks.TransactionRepository{}
			scheduleRepo := &mocks.ScheduleRepository{}
			journalRepo := &mocks.JournalRepository{}
			fundingRepo := &mocks.FundingRepository{}
			outboxRepo := &mocks.OutboxRepository{}

			var payment *aggregate.Payment
			if tt.name == "Success Installment Reversal" {
				payment = &aggregate.Payment{
					ID:             "pay-123",
					AccountID:      "acc-123",
					Status:         valueobject.PaymentStatusCompleted,
					Amount:         "200.0000",
					CurrencyCode:   "IDR",
					IdempotencyKey: "idem-123",
				}
			} else {
				payment = &aggregate.Payment{
					ID:     "pay-123",
					Status: valueobject.PaymentStatusReversed,
				}
			}

			tt.setupMocks(txManager, uow, paymentRepo, accountRepo, txnRepo, scheduleRepo, journalRepo, fundingRepo, outboxRepo, payment)

			uc := usecase.NewReversePaymentUsecase(txManager, mapper)
			err := uc.Execute(context.Background(), tt.paymentID)

			tt.check(t, err, payment)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			paymentRepo.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
			txnRepo.AssertExpectations(t)
			scheduleRepo.AssertExpectations(t)
			journalRepo.AssertExpectations(t)
			fundingRepo.AssertExpectations(t)
			outboxRepo.AssertExpectations(t)
		})
	}
}

func strPtr(s string) *string { return &s }
