package usecase_test

import (
	"context"
	"github.com/crediq/core/pkg/util/decimal"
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
	"github.com/stretchr/testify/require"
)

type drawdownHarness struct {
	txManager    *mocks.TransactionManager
	uow          *mocks.UnitOfWork
	accountRepo  *mocks.AccountRepository
	drawdownRepo *mocks.DrawdownRepository
	txnRepo      *mocks.TransactionRepository
	journalRepo  *mocks.JournalRepository
	fundingRepo  *mocks.FundingRepository
	outboxRepo   *mocks.OutboxRepository

	closureErr error
	savedTxns  []entity.CreditTransaction
}

func newDrawdownHarness(account *aggregate.CreditAccount) *drawdownHarness {
	h := &drawdownHarness{
		txManager:    &mocks.TransactionManager{},
		uow:          &mocks.UnitOfWork{},
		accountRepo:  &mocks.AccountRepository{},
		drawdownRepo: &mocks.DrawdownRepository{},
		txnRepo:      &mocks.TransactionRepository{},
		journalRepo:  &mocks.JournalRepository{},
		fundingRepo:  &mocks.FundingRepository{},
		outboxRepo:   &mocks.OutboxRepository{},
	}
	h.accountRepo.On("GetByIDForUpdate", mock.Anything, account.ID).Return(account, nil)
	h.accountRepo.On("Update", mock.Anything, mock.Anything).Return(nil).Maybe()
	h.outboxRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Maybe()
	h.journalRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Maybe()
	h.txnRepo.On("Create", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		h.savedTxns = append(h.savedTxns, *args.Get(1).(*entity.CreditTransaction))
	}).Return(nil).Maybe()
	h.fundingRepo.On("ListSourcesByCompanyAndCurrency", mock.Anything, mock.Anything, mock.Anything).Return([]aggregate.FundingSource{
		{ID: "f-1", CompanyID: account.CompanyID, CurrencyCode: "IDR", TotalFacilityLimit: "100000000.0000", UtilizedFacility: "0.0000"},
	}, nil).Maybe()
	h.fundingRepo.On("ListAllocationsByAccountID", mock.Anything, mock.Anything).Return([]entity.FundingAllocation(nil), nil).Maybe()
	h.fundingRepo.On("CreateAllocation", mock.Anything, mock.Anything).Return(nil).Maybe()
	h.fundingRepo.On("UpdateSource", mock.Anything, mock.Anything).Return(nil).Maybe()

	h.uow.On("AccountRepo").Return(h.accountRepo)
	h.uow.On("DrawdownRepo").Return(h.drawdownRepo)
	h.uow.On("TransactionRepo").Return(h.txnRepo)
	h.uow.On("JournalRepo").Return(h.journalRepo)
	h.uow.On("FundingRepo").Return(h.fundingRepo)
	h.uow.On("OutboxRepo").Return(h.outboxRepo)
	h.txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		fn := args.Get(1).(func(repository.UnitOfWork) error)
		h.closureErr = fn(h.uow)
	}).Return(nil)
	return h
}

func (h *drawdownHarness) usecase() usecase.DrawdownUsecase {
	return usecase.NewDrawdownUsecase(h.txManager, integration.NewOutboxMapper(integration.DefaultMappers()...))
}

func card() *aggregate.CreditAccount {
	return &aggregate.CreditAccount{
		ID: "card-1", CompanyID: "co-1", State: valueobject.AccountStateActive, CurrencyCode: "IDR",
		RepaymentStructure: string(valueobject.RepaymentStructureStatement),
		CreditLimit:        "1000000.0000", EodBalancePrincipal: "0.0000", ReservedAmount: "0.0000", OriginalPrincipal: "0.0000",
	}
}

func TestDrawdownUsecase_Authorize_SavesTheHold(t *testing.T) {
	account := card()
	h := newDrawdownHarness(account)
	var saved *entity.Drawdown
	h.drawdownRepo.On("Create", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		saved = args.Get(1).(*entity.Drawdown)
	}).Return(nil)

	id, err := h.usecase().Authorize(context.Background(), "card-1", decimal.FromFloat(400000))

	require.NoError(t, err)
	require.NoError(t, h.closureErr)
	require.NotNil(t, saved)
	assert.Equal(t, saved.ID, id)
	assert.Equal(t, valueobject.DrawdownStatusAuthorized, saved.Status)
	assert.Equal(t, "400000.0000", saved.Amount)
	assert.Equal(t, "400000.0000", account.ReservedAmount)
}

// F-14: going over the limit is a rule violation the caller can fix, and nothing is saved.
func TestDrawdownUsecase_Authorize_OverLimitSavesNothing(t *testing.T) {
	account := card()
	h := newDrawdownHarness(account)

	_, _ = h.usecase().Authorize(context.Background(), "card-1", decimal.FromFloat(1500000))

	require.Error(t, h.closureErr)
	assert.ErrorIs(t, h.closureErr, aggregate.ErrInsufficientLimit)
	h.drawdownRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	assert.Equal(t, "0.0000", account.ReservedAmount)
}

func TestDrawdownUsecase_Settle_ClosesTheHoldOnce(t *testing.T) {
	account := card()
	account.ReservedAmount = "400000.0000"
	h := newDrawdownHarness(account)
	hold := entity.BuildDrawdown("co-1", "card-1", "400000.0000")
	h.drawdownRepo.On("GetByIDForUpdate", mock.Anything, "co-1", "card-1", hold.ID).Return(hold, nil)
	h.drawdownRepo.On("Update", mock.Anything, hold).Return(nil)

	err := h.usecase().Settle(context.Background(), "card-1", hold.ID, decimal.FromFloat(300000))

	require.NoError(t, err)
	require.NoError(t, h.closureErr)
	assert.Equal(t, valueobject.DrawdownStatusSettled, hold.Status)
	assert.Equal(t, "300000.0000", account.EodBalancePrincipal)
	assert.Equal(t, "0.0000", account.ReservedAmount)
	require.Len(t, h.savedTxns, 1)
	assert.Equal(t, "300000.0000", h.savedTxns[0].Amount)
	require.NotNil(t, h.savedTxns[0].DrawdownID)
	assert.Equal(t, hold.ID, *h.savedTxns[0].DrawdownID)
}

// F-05: an id that was never authorized must be refused, with nothing written.
func TestDrawdownUsecase_Settle_UnknownDrawdownIsRefused(t *testing.T) {
	account := card()
	h := newDrawdownHarness(account)
	h.drawdownRepo.On("GetByIDForUpdate", mock.Anything, "co-1", "card-1", "NEVER-AUTHORIZED").Return(nil, aggregate.ErrDrawdownNotFound)

	_ = h.usecase().Settle(context.Background(), "card-1", "NEVER-AUTHORIZED", decimal.FromFloat(900000))

	require.Error(t, h.closureErr)
	assert.ErrorIs(t, h.closureErr, aggregate.ErrDrawdownNotFound)
	assert.Empty(t, h.savedTxns)
	assert.Equal(t, "0.0000", account.EodBalancePrincipal)
}

func TestDrawdownUsecase_Settle_SecondSettlementIsRefused(t *testing.T) {
	account := card()
	h := newDrawdownHarness(account)
	hold := entity.BuildDrawdown("co-1", "card-1", "400000.0000")
	hold.Status = valueobject.DrawdownStatusSettled
	h.drawdownRepo.On("GetByIDForUpdate", mock.Anything, "co-1", "card-1", hold.ID).Return(hold, nil)

	_ = h.usecase().Settle(context.Background(), "card-1", hold.ID, decimal.FromFloat(400000))

	require.Error(t, h.closureErr)
	assert.ErrorIs(t, h.closureErr, aggregate.ErrDrawdownNotAuthorized)
	assert.Empty(t, h.savedTxns)
	assert.Equal(t, "0.0000", account.EodBalancePrincipal)
}

func TestDrawdownUsecase_Settle_AboveAuthorizationIsRefused(t *testing.T) {
	account := card()
	account.ReservedAmount = "100000.0000"
	h := newDrawdownHarness(account)
	hold := entity.BuildDrawdown("co-1", "card-1", "100000.0000")
	h.drawdownRepo.On("GetByIDForUpdate", mock.Anything, "co-1", "card-1", hold.ID).Return(hold, nil)

	_ = h.usecase().Settle(context.Background(), "card-1", hold.ID, decimal.FromFloat(900000))

	require.Error(t, h.closureErr)
	assert.ErrorIs(t, h.closureErr, aggregate.ErrDrawdownAmountExceeded)
	assert.Empty(t, h.savedTxns)
	assert.Equal(t, valueobject.DrawdownStatusAuthorized, hold.Status)
}
