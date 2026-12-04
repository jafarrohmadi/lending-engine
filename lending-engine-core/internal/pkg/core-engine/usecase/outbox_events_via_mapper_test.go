package usecase_test

import (
	"context"
	"encoding/json"
	"github.com/crediq/core/pkg/util/decimal"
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
	"github.com/stretchr/testify/require"
)

func outboxOfType(events []*repository.OutboxEvent, t repository.OutboxEventType) []*repository.OutboxEvent {
	var out []*repository.OutboxEvent
	for _, e := range events {
		if e.EventType == t {
			out = append(out, e)
		}
	}
	return out
}

func TestDrawdownUsecase_Authorize_WritesOneAuthorizedEvent(t *testing.T) {
	account := card()
	h := newDrawdownHarness(account)
	var written []*repository.OutboxEvent
	h.outboxRepo.ExpectedCalls = nil
	h.outboxRepo.On("Create", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		written = append(written, args.Get(1).(*repository.OutboxEvent))
	}).Return(nil)
	h.drawdownRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

	id, err := h.usecase().Authorize(context.Background(), "card-1", decimal.FromFloat(400000))
	require.NoError(t, err)
	require.NoError(t, h.closureErr)

	require.Len(t, written, 1)
	evt := written[0]
	assert.Equal(t, repository.OutboxEventType("ACCOUNT_DRAWDOWN_AUTHORIZED"), evt.EventType)
	assert.Equal(t, "co-1", evt.CompanyID)
	assert.Equal(t, "card-1", evt.AggregateID)
	assert.JSONEq(t, `{"drawdown_id":"`+id+`","account_id":"card-1","amount":400000.00,"status":"AUTHORIZED"}`, evt.Payload)
}

func TestCalculateEOD_StatementDay_WritesOneStatementIssuedEvent(t *testing.T) {
	now := time.Date(2026, 7, 8, 10, 0, 0, 0, time.UTC)
	account := &aggregate.CreditAccount{
		ID: "acc-123", CompanyID: "comp-456", State: valueobject.AccountStateActive,
		RepaymentStructure: "STATEMENT_BASED", BillingCycleDate: 8, CurrencyCode: "IDR",
		EodBalancePrincipal: "1000.0000",
	}
	uow := &mocks.UnitOfWork{}
	accountRepo := &mocks.AccountRepository{}
	txnRepo := &mocks.TransactionRepository{}
	statementRepo := &mocks.BillingStatementRepository{}
	outboxRepo := &mocks.OutboxRepository{}

	var saved *entity.BillingStatement
	var written []*repository.OutboxEvent
	accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-123").Return(account, nil)
	accountRepo.On("Update", mock.Anything, account).Return(nil)
	txnRepo.On("ListByAccountID", mock.Anything, "acc-123").Return([]entity.CreditTransaction(nil), nil)
	statementRepo.On("ListByAccountID", mock.Anything, "acc-123").Return([]entity.BillingStatement{}, nil)
	statementRepo.On("Create", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		saved = args.Get(1).(*entity.BillingStatement)
	}).Return(nil)
	statementRepo.On("Update", mock.Anything, mock.Anything).Return(nil)
	outboxRepo.On("Create", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		written = append(written, args.Get(1).(*repository.OutboxEvent))
	}).Return(nil)
	uow.On("AccountRepo").Return(accountRepo)
	uow.On("TransactionRepo").Return(txnRepo)
	uow.On("StatementRepo").Return(statementRepo)
	uow.On("OutboxRepo").Return(outboxRepo)

	uc := usecase.NewCalculateEODUsecase(fakeTxManager{uow}, integration.NewOutboxMapper(integration.DefaultMappers()...))
	require.NoError(t, uc.ExecuteForAccount(context.Background(), "acc-123", now))

	require.NotNil(t, saved)
	issued := outboxOfType(written, repository.OutboxEventStatementIssued)
	require.Len(t, issued, 1)
	assert.Equal(t, "comp-456", issued[0].CompanyID)
	assert.Equal(t, "acc-123", issued[0].AggregateID)

	var payload map[string]string
	require.NoError(t, json.Unmarshal([]byte(issued[0].Payload), &payload))
	assert.Equal(t, map[string]string{
		"statement_id":   saved.ID,
		"account_id":     "acc-123",
		"statement_date": saved.StatementDate.Format(time.RFC3339),
		"due_date":       saved.DueDate.Format(time.RFC3339),
	}, payload)
}

// F-17: EOD books the scheduled interest earned since the last run and leaves the bill alone.
func TestCalculateEOD_RecognisesEarnedScheduleInterestOnly(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	due := time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC)
	now := time.Date(2026, 1, 16, 1, 0, 0, 0, time.UTC) // 15 of 30 days
	account := &aggregate.CreditAccount{
		ID: "acc-9", CompanyID: "co-9", State: valueobject.AccountStateActive, CurrencyCode: "IDR",
		RepaymentStructure: string(valueobject.RepaymentStructureInstallment), InterestType: "DECLINING_BALANCE",
		InterestRate: "0.24", EodBalancePrincipal: "1000.0000", OriginalPrincipal: "1000.0000",
	}
	schedules := []entity.InstallmentSchedule{{
		ID: "s1", StartDate: &start, DueDate: due, State: valueobject.ScheduleStatePending,
		ExpectedPrincipalAmt: "1000.0000", ExpectedInterestAmt: "300.0000",
		DuePrincipalAmt: "1000.0000", DueInterestAmt: "300.0000", DueFeeAmt: "0.0000", DuePenaltyAmt: "0.0000",
		PaidPrincipalAmt: "0.0000", PaidInterestAmt: "0.0000", PaidFeeAmt: "0.0000", PaidPenaltyAmt: "0.0000",
	}}
	// 100 was recognised by earlier runs.
	earlier := []entity.CreditTransaction{*entity.BuildCreditTransaction("co-9", "acc-9", valueobject.EntryTypeDebit, valueobject.TransactionTypeInterestAccrual, "100.0000", "IDR", "EOD")}

	uow := &mocks.UnitOfWork{}
	accountRepo, txnRepo, scheduleRepo := &mocks.AccountRepository{}, &mocks.TransactionRepository{}, &mocks.ScheduleRepository{}
	var saved []entity.CreditTransaction
	var savedSchedules []entity.InstallmentSchedule
	accountRepo.On("GetByIDForUpdate", mock.Anything, "acc-9").Return(account, nil)
	accountRepo.On("Update", mock.Anything, account).Return(nil)
	txnRepo.On("ListByAccountID", mock.Anything, "acc-9").Return(earlier, nil)
	txnRepo.On("Create", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		saved = append(saved, *args.Get(1).(*entity.CreditTransaction))
	}).Return(nil)
	scheduleRepo.On("ListByAccountID", mock.Anything, "acc-9").Return(schedules, nil)
	scheduleRepo.On("Update", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		savedSchedules = append(savedSchedules, *args.Get(1).(*entity.InstallmentSchedule))
	}).Return(nil)
	uow.On("AccountRepo").Return(accountRepo)
	uow.On("TransactionRepo").Return(txnRepo)
	uow.On("ScheduleRepo").Return(scheduleRepo)

	uc := usecase.NewCalculateEODUsecase(fakeTxManager{uow}, integration.NewOutboxMapper(integration.DefaultMappers()...))
	require.NoError(t, uc.ExecuteForAccount(context.Background(), "acc-9", now))

	require.Len(t, saved, 1)
	assert.Equal(t, valueobject.TransactionTypeInterestAccrual, saved[0].TransactionType)
	assert.Equal(t, "50.0000", saved[0].Amount, "150 earned minus 100 already booked")
	require.Len(t, savedSchedules, 1)
	assert.Equal(t, "300.0000", savedSchedules[0].DueInterestAmt, "the bill is the schedule")
	assert.Equal(t, "300.0000", account.DueInterest)
}
