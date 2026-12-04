package module

import (
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/crediq/core/api/middleware/rbactest"
)

// security-fixes 5.3: every route the module registers under /api/v1 is checked against the RBAC
// policy. Controllers are nil because the handlers are only registered, never called.
func TestRBAC_ModuleRoutesMatchPolicy(t *testing.T) {
	v1 := chi.NewRouter()
	registerCompanyRoutes(v1, nil)
	registerProductRoutes(v1, nil, nil, nil)
	registerCollectionRoutes(v1, nil, nil, nil, nil)
	registerWebhookRoutes(v1, nil)

	if n := rbactest.CheckRoutes(t, v1, "/api/v1"); n < 9 {
		t.Fatalf("checked %d routes, expected at least 9", n)
	}
}
