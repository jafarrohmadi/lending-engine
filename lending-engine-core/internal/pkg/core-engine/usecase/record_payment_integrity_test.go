package usecase_test

import (
	"context"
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
	"github.com/stretchr/testify/require"
)

type paymentHarness struct {
	txManager     *mocks.TransactionManager
	uow           *mocks.UnitOfWork
	accountRepo   *mocks.AccountRepository
	scheduleRepo  *mocks.ScheduleRepository
	statementRepo *mocks.BillingStatementRepository
	txnRepo       *mocks.TransactionRepository
	journalRepo   *mocks.JournalRepository
	paymentRepo   *mocks.PaymentRepository
	fundingRepo   *mocks.FundingRepository
	outboxRepo    *mocks.OutboxRepository

	createdTxns  []entity.CreditTransaction
	createdPay   *aggregate.Payment
	closureError error
}

func newPaymentHarness(account *aggregate.CreditAccount) *paymentHarness {
	h := &paymentHarness{
		txManager:     &mocks.TransactionManager{},
		uow:           &mocks.UnitOfWork{},
		accountRepo:   &mocks.AccountRepository{},
		scheduleRepo:  &mocks.ScheduleRepository{},
		statementRepo: &mocks.BillingStatementRepository{},
		txnRepo:       &mocks.TransactionRepository{},
		journalRepo:   &mocks.JournalRepository{},
		paymentRepo:   &mocks.PaymentRepository{},
		fundingRepo:   &mocks.FundingRepository{},
		outboxRepo:    &mocks.OutboxRepository{},
	}
	h.accountRepo.On("GetByIDForUpdate", mock.Anything, account.ID).Return(account, nil)
	h.accountRepo.On("Update", mock.Anything, mock.Anything).Return(nil)
	h.txnRepo.On("Create", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		h.createdTxns = append(h.createdTxns, *args.Get(1).(*entity.CreditTransaction))
	}).Return(nil)
	h.paymentRepo.On("Create", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		h.createdPay = args.Get(1).(*aggregate.Payment)
	}).Return(nil)
	h.journalRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Maybe()
	h.outboxRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Maybe()
	h.fundingRepo.On("ListAllocationsByAccountID", mock.Anything, mock.Anything).Return([]entity.FundingAllocation{}, nil).Maybe()

	h.uow.On("AccountRepo").Return(h.accountRepo)
	h.uow.On("ScheduleRepo").Return(h.scheduleRepo)
	h.uow.On("StatementRepo").Return(h.statementRepo)
	h.uow.On("TransactionRepo").Return(h.txnRepo)
	h.uow.On("JournalRepo").Return(h.journalRepo)
	h.uow.On("PaymentRepo").Return(h.paymentRepo)
	h.uow.On("FundingRepo").Return(h.fundingRepo)
	h.uow.On("OutboxRepo").Return(h.outboxRepo)
	h.txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		fn := args.Get(1).(func(repository.UnitOfWork) error)
		h.closureError = fn(h.uow)
	}).Return(nil)
	return h
}

func (h *paymentHarness) execute(accountID string, cmd command.RecordPaymentCommand) error {
	mapper := integration.NewOutboxMapper(integration.DefaultMappers()...)
	_, _ = usecase.NewRecordPaymentUsecase(h.txManager, mapper).Execute(context.Background(), accountID, cmd)
	return h.closureError
}

func paymentCmd(amount, currency string) command.RecordPaymentCommand {
	return command.RecordPaymentCommand{
		CompanyID: "comp-1", Amount: amount, CurrencyCode: currency,
		IdempotencyKey: "k1", PaymentMethod: "VA", PaymentChannel: "BCA", ExternalReference: "ref",
	}
}

func installmentAccount() *aggregate.CreditAccount {
	return &aggregate.CreditAccount{
		ID: "acc-1", CompanyID: "comp-1", State: valueobject.AccountStateActive, CurrencyCode: "IDR",
		RepaymentStructure:       string(valueobject.RepaymentStructureInstallment),
		RepaymentAllocationOrder: "PENALTY,FEE,INTEREST,PRINCIPAL",
		OverpaymentHandling:      string(valueobject.OverpaymentAdvancePayment),
		EodBalancePrincipal:      "500.0000", AdvancePaymentBalance: "0.0000",
		DuePrincipal: "500.0000", DueInterest: "0.0000", DuePenalty: "0.0000", DueFee: "0.0000",
		PaidPrincipal: "0.0000", PaidInterest: "0.0000", PaidPenalty: "0.0000", PaidFee: "0.0000",
	}
}

// F-11: a payment in another currency must be refused before anything is written.
func TestRecordPayment_RejectsCurrencyMismatch(t *testing.T) {
	account := installmentAccount()
	h := newPaymentHarness(account)

	err := h.execute("acc-1", paymentCmd("100.0000", "USD"))

	require.Error(t, err)
	assert.ErrorIs(t, err, aggregate.ErrCurrencyMismatch)
	assert.Nil(t, h.createdPay, "no payment row may be written")
	assert.Empty(t, h.createdTxns, "no ledger transaction may be written")
}

// F-02: transactions reference the payment, and installment transactions reference the schedule.
func TestRecordPayment_LinksTransactionsToPaymentAndSchedule(t *testing.T) {
	account := installmentAccount()
	h := newPaymentHarness(account)
	h.scheduleRepo.On("ListByAccountID", mock.Anything, "acc-1").Return([]entity.InstallmentSchedule{
		{ID: "s1", State: valueobject.ScheduleStatePending, DuePrincipalAmt: "500.0000", DueInterestAmt: "0.0000", DueFeeAmt: "0.0000", DuePenaltyAmt: "0.0000",
			PaidPrincipalAmt: "0.0000", PaidInterestAmt: "0.0000", PaidFeeAmt: "0.0000", PaidPenaltyAmt: "0.0000"},
	}, nil)
	h.scheduleRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

	require.NoError(t, h.execute("acc-1", paymentCmd("200.0000", "IDR")))

	require.NotNil(t, h.createdPay)
	require.NotEmpty(t, h.createdTxns)
	for _, txn := range h.createdTxns {
		require.NotNil(t, txn.PaymentID, "transaction %s has no payment link", txn.TransactionType)
		assert.Equal(t, h.createdPay.ID, *txn.PaymentID)
		require.NotNil(t, txn.ScheduleID, "transaction %s has no schedule link", txn.TransactionType)
		assert.Equal(t, "s1", *txn.ScheduleID)
	}
	assert.Equal(t, "300.0000", account.EodBalancePrincipal, "principal balance drops at payment time")
}

// F-07: an overpayment on a statement account is credited once and recorded once.
func TestRecordPayment_StatementOverpaymentCreditedOnce(t *testing.T) {
	account := installmentAccount()
	account.RepaymentStructure = string(valueobject.RepaymentStructureStatement)
	h := newPaymentHarness(account)
	h.statementRepo.On("ListByAccountID", mock.Anything, "acc-1").Return([]entity.BillingStatement{}, nil)

	require.NoError(t, h.execute("acc-1", paymentCmd("100.0000", "IDR")))

	assert.Equal(t, "100.0000", account.AdvancePaymentBalance)
	overpayments := 0
	for _, txn := range h.createdTxns {
		if txn.TransactionType == valueobject.TransactionTypeOverpayment {
			overpayments++
			assert.Equal(t, "100.0000", txn.Amount)
			require.NotNil(t, txn.PaymentID)
		}
	}
	assert.Equal(t, 1, overpayments)
}

// F-02/F-07 for installment accounts: the overpayment gets a transaction too.
func TestRecordPayment_InstallmentOverpaymentRecorded(t *testing.T) {
	account := installmentAccount()
	h := newPaymentHarness(account)
	h.scheduleRepo.On("ListByAccountID", mock.Anything, "acc-1").Return([]entity.InstallmentSchedule{
		{ID: "s1", State: valueobject.ScheduleStatePending, DuePrincipalAmt: "100.0000", DueInterestAmt: "0.0000", DueFeeAmt: "0.0000", DuePenaltyAmt: "0.0000",
			PaidPrincipalAmt: "0.0000", PaidInterestAmt: "0.0000", PaidFeeAmt: "0.0000", PaidPenaltyAmt: "0.0000"},
	}, nil)
	h.scheduleRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

	require.NoError(t, h.execute("acc-1", paymentCmd("150.0000", "IDR")))

	assert.Equal(t, "50.0000", account.AdvancePaymentBalance)
	var found bool
	for _, txn := range h.createdTxns {
		if txn.TransactionType == valueobject.TransactionTypeOverpayment {
			found = true
			assert.Equal(t, "50.0000", txn.Amount)
		}
	}
	assert.True(t, found, "overpayment transaction expected")
}
