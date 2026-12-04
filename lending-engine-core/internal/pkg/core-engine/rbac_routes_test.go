package core_engine

import (
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/crediq/core/api/middleware/rbactest"
)

// security-fixes 5.3: every route the core engine registers under /api/v1 is checked against the
// RBAC policy, so a new route without a policy line fails here. Controllers are nil because the
// handlers are only registered, never called.
func TestRBAC_CoreEngineRoutesMatchPolicy(t *testing.T) {
	v1 := chi.NewRouter()
	registerAccountRoutes(v1, nil, nil, nil, nil, nil, nil)
	registerScheduleRoutes(v1, nil)
	registerPaymentRoutes(v1, nil, nil, nil)
	registerTransactionRoutes(v1, nil, nil)
	registerStatementRoutes(v1, nil)
	registerFundingRoutes(v1, nil)
	registerEODRoutes(v1, nil)
	registerJournalRoutes(v1, nil)
	registerDrawdownRoutes(v1, nil)
	registerSettlementRoutes(v1, nil, nil)

	if n := rbactest.CheckRoutes(t, v1, "/api/v1"); n < 21 {
		t.Fatalf("checked %d routes, expected at least 21", n)
	}
}
