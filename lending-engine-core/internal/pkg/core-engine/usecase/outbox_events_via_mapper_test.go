package usecase_test

import (
	"context"
	"encoding/json"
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

	id, err := h.usecase().Authorize(context.Background(), "card-1", 400000)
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
