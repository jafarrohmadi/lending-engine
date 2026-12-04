package auth

import (
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/crediq/core/api/middleware/rbactest"
)

// security-fixes 5.3: the auth routes behind RequireAuth are checked against the RBAC policy.
// Login is public (no RequireAuth), so it is skipped.
func TestRBAC_AuthRoutesMatchPolicy(t *testing.T) {
	r := chi.NewRouter()
	registerAuthRoutes(r, nil)

	if n := rbactest.CheckRoutes(t, r, "", "POST /api/v1/auth/login"); n != 4 {
		t.Fatalf("checked %d routes, expected 4 (register, me, refresh, logout)", n)
	}
}
