package integration_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/application/integration"
	"github.com/crediq/core/internal/pkg/core-engine/domain/event"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/pkg/util/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The STATEMENT_ISSUED and ACCOUNT_DRAWDOWN_AUTHORIZED events used to be written as hand-formatted
// JSON in the usecases. They now go through the mapper; consumers must receive the same bytes.

func TestMapper_StatementIssued_KeepsThePayload(t *testing.T) {
	loc := time.FixedZone("WIB", 7*3600)
	stmtDate := time.Date(2026, 6, 25, 0, 5, 0, 0, loc)
	dueDate := stmtDate.AddDate(0, 0, 15)
	evt := event.NewStatementIssued("stmt-1", "acc-1", "co-1", stmtDate, dueDate)

	out, err := integration.NewOutboxMapper(integration.DefaultMappers()...).MapEvent(evt)
	require.NoError(t, err)

	legacy := fmt.Sprintf(`{"statement_id":"%s","account_id":"%s","statement_date":"%s","due_date":"%s"}`,
		"stmt-1", "acc-1", stmtDate.Format(time.RFC3339), dueDate.Format(time.RFC3339))
	assert.Equal(t, legacy, out.Payload)
	assert.Equal(t, repository.OutboxEventStatementIssued, out.EventType)
	assert.Equal(t, repository.OutboxAggregateAccount, out.AggregateType)
	assert.Equal(t, "acc-1", out.AggregateID)
	assert.Equal(t, "co-1", out.CompanyID)
}

func TestMapper_DrawdownAuthorized_KeepsThePayload(t *testing.T) {
	for _, amount := range []float64{400000, 1234.5, 0.01} {
		evt := event.NewDrawdownAuthorized("dd-1", "card-1", "co-1", decimal.FromFloat(amount), "IDR")

		out, err := integration.NewOutboxMapper(integration.DefaultMappers()...).MapEvent(evt)
		require.NoError(t, err)

		legacy := fmt.Sprintf(`{"drawdown_id":"%s","account_id":"%s","amount":%.2f,"status":"AUTHORIZED"}`, "dd-1", "card-1", amount)
		assert.Equal(t, legacy, out.Payload)
		assert.Equal(t, repository.OutboxEventType("ACCOUNT_DRAWDOWN_AUTHORIZED"), out.EventType)
		assert.Equal(t, repository.OutboxAggregateAccount, out.AggregateType)
		assert.Equal(t, "card-1", out.AggregateID)
		assert.Equal(t, "co-1", out.CompanyID)
	}
}
