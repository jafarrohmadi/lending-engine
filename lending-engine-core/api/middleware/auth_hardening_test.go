package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var okHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })

func tokenFor(t *testing.T, role string) string {
	t.Helper()
	tok, err := SignJWT(AuthClaims{UserID: "u-" + role, CompanyID: "comp-a", Role: role, Exp: time.Now().Add(time.Hour).Unix()})
	require.NoError(t, err)
	return tok
}

func serve(h http.Handler, method, path, token string) int {
	req := httptest.NewRequest(method, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("X-Company-Id", "comp-a")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

// Leaving AUTH_REQUIRED unset used to let anonymous requests through. It now denies them.
func TestAuthDefaultIsRequired(t *testing.T) {
	t.Setenv("JWT_SIGNING_KEY", "test-unit-signing-key-32-bytes!!")
	protected := RequireAuth(okHandler)

	t.Run("unset means required", func(t *testing.T) {
		t.Setenv("AUTH_REQUIRED", "")
		t.Setenv("APP_ENV", "development")
		assert.Equal(t, http.StatusUnauthorized, serve(protected, "GET", "/api/v1/products", ""))
	})
	t.Run("true means required", func(t *testing.T) {
		t.Setenv("AUTH_REQUIRED", "true")
		assert.Equal(t, http.StatusUnauthorized, serve(protected, "GET", "/api/v1/products", ""))
	})
	t.Run("explicit false opens it in development", func(t *testing.T) {
		t.Setenv("AUTH_REQUIRED", "false")
		t.Setenv("APP_ENV", "development")
		assert.Equal(t, http.StatusOK, serve(protected, "GET", "/api/v1/products", ""))
	})
	t.Run("false is ignored in production", func(t *testing.T) {
		t.Setenv("AUTH_REQUIRED", "false")
		t.Setenv("APP_ENV", "production")
		assert.Equal(t, http.StatusUnauthorized, serve(protected, "GET", "/api/v1/products", ""))
	})
}

// Roles are checked against whole path segments. A substring match let an id like "freeze-me"
// pass for the freeze action.
func TestRBAC_MatchesWholeSegments(t *testing.T) {
	t.Setenv("JWT_SIGNING_KEY", "test-unit-signing-key-32-bytes!!")
	t.Setenv("AUTH_REQUIRED", "true")
	protected := RequireAuth(okHandler)
	risk, ops, auditor, admin := tokenFor(t, "RISK"), tokenFor(t, "OPS"), tokenFor(t, "AUDITOR"), tokenFor(t, "ADMIN")

	tests := []struct {
		name   string
		token  string
		method string
		path   string
		want   int
	}{
		{"RISK may freeze", risk, "PATCH", "/api/v1/credit-accounts/acc-1/freeze", 200},
		{"RISK may unfreeze", risk, "PATCH", "/api/v1/credit-accounts/acc-1/unfreeze", 200},
		{"RISK may write off", risk, "POST", "/api/v1/credit-accounts/acc-1/write-off", 200},
		{"RISK may restructure", risk, "POST", "/api/v1/credit-accounts/acc-1/restructure", 200},
		{"RISK may open collection actions", risk, "POST", "/api/v1/collections/c1/actions", 200},
		{"RISK may not take payments", risk, "POST", "/api/v1/credit-accounts/acc-1/payments", 403},
		{"an id that merely contains 'freeze' does not give RISK a payment", risk, "POST", "/api/v1/credit-accounts/freeze-me/payments", 403},
		{"an id that merely contains 'collections' does not either", risk, "POST", "/api/v1/credit-accounts/my-collections/payments", 403},
		{"doubled slashes do not change the answer", risk, "POST", "/api/v1//credit-accounts//acc-1//payments", 403},
		{"OPS may disburse", ops, "POST", "/api/v1/credit-accounts/acc-1/disburse", 200},
		{"OPS may not write off", ops, "POST", "/api/v1/credit-accounts/acc-1/write-off", 403},
		{"OPS may not write off with a doubled slash", ops, "POST", "/api/v1/credit-accounts/acc-1//write-off", 403},
		{"OPS may not create companies", ops, "POST", "/api/v1/companies", 403},
		{"OPS may not register webhooks", ops, "POST", "/api/v1/webhooks", 403},
		{"OPS may not create funding sources", ops, "POST", "/api/v1/funding", 403},
		{"OPS may not register users", ops, "POST", "/api/v1/auth/register", 403},
		{"an id containing 'write-off' does not lock OPS out of paying", ops, "POST", "/api/v1/credit-accounts/write-off-1/payments", 200},
		{"OPS may read", ops, "GET", "/api/v1/journal-entries", 200},
		{"AUDITOR may read", auditor, "GET", "/api/v1/credit-accounts", 200},
		{"AUDITOR may not write", auditor, "POST", "/api/v1/credit-accounts/acc-1/payments", 403},
		{"ADMIN may do anything", admin, "POST", "/api/v1/credit-accounts/acc-1/write-off", 200},
		{"AUDITOR may log out", auditor, "POST", "/api/v1/auth/logout", 200},
		{"RISK may log out", risk, "POST", "/api/v1/auth/logout", 200},
		{"AUDITOR may refresh its token", auditor, "POST", "/api/v1/auth/refresh", 200},
		{"RISK may refresh its token", risk, "POST", "/api/v1/auth/refresh", 200},
		{"but AUDITOR still cannot register users", auditor, "POST", "/api/v1/auth/register", 403},
		// Anchored policy table (5.4): a mutation on a path without a policy line is denied for
		// every role except ADMIN, and an action word in the wrong position does not count.
		{"OPS may not mutate an unlisted route", ops, "POST", "/api/v1/new-feature", 403},
		{"OPS may not DELETE a listed path", ops, "DELETE", "/api/v1/credit-accounts/acc-1/payments", 403},
		{"RISK may not use 'freeze' on another resource", risk, "POST", "/api/v1/payments/p1/freeze", 403},
		{"RISK may not POST to the PATCH-only freeze route", risk, "POST", "/api/v1/credit-accounts/acc-1/freeze", 403},
		{"RISK may open a collection case", risk, "POST", "/api/v1/collections", 200},
		{"ADMIN may still call an unlisted route", admin, "POST", "/api/v1/new-feature", 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, serve(protected, tt.method, tt.path, tt.token))
		})
	}
}

// A logout on one instance must be noticed by the others. The fake store plays the shared database.
type sharedRevocations struct {
	mu      sync.Mutex
	revoked map[string]int64
	calls   int32
	err     error
}

func (s *sharedRevocations) lookup(_ context.Context, hash string) (bool, int64, error) {
	atomic.AddInt32(&s.calls, 1)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return false, 0, s.err
	}
	exp, ok := s.revoked[hash]
	return ok, exp, nil
}

func (s *sharedRevocations) revoke(token string, exp int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.revoked[HashToken(token)] = exp
}

func resetRevocationState(t *testing.T) {
	t.Helper()
	resetAll := func() {
		SetRevocationLookup(nil)
		revokedMu.Lock()
		revokedTokens = map[string]int64{}
		revokedMu.Unlock()
		notRevokedMu.Lock()
		notRevokedUntil = map[string]time.Time{}
		notRevokedMu.Unlock()
	}
	resetAll()
	t.Cleanup(resetAll)
}

func TestRevocation_SeenAcrossInstances(t *testing.T) {
	t.Setenv("JWT_SIGNING_KEY", "test-unit-signing-key-32-bytes!!")
	t.Setenv("AUTH_REQUIRED", "true")
	resetRevocationState(t)
	shared := &sharedRevocations{revoked: map[string]int64{}}
	SetRevocationLookup(shared.lookup)
	protected := RequireAuth(okHandler)
	token := tokenFor(t, "OPS")

	require.Equal(t, http.StatusOK, serve(protected, "GET", "/api/v1/products", token))

	// Another instance revokes it. This instance only learns it from the shared store.
	shared.revoke(token, time.Now().Add(time.Hour).Unix())

	// Still inside the cache window the earlier "not revoked" answer is reused.
	assert.Equal(t, http.StatusOK, serve(protected, "GET", "/api/v1/products", token))

	// Once the window has passed, the next request asks the store and is refused.
	notRevokedMu.Lock()
	notRevokedUntil[HashToken(token)] = time.Now().Add(-time.Second)
	notRevokedMu.Unlock()
	assert.Equal(t, http.StatusUnauthorized, serve(protected, "GET", "/api/v1/products", token))

	// And from then on it is remembered locally without more lookups.
	before := atomic.LoadInt32(&shared.calls)
	assert.Equal(t, http.StatusUnauthorized, serve(protected, "GET", "/api/v1/products", token))
	assert.Equal(t, before, atomic.LoadInt32(&shared.calls))
}

func TestRevocation_CachesNotRevokedAnswers(t *testing.T) {
	t.Setenv("JWT_SIGNING_KEY", "test-unit-signing-key-32-bytes!!")
	t.Setenv("AUTH_REQUIRED", "true")
	resetRevocationState(t)
	shared := &sharedRevocations{revoked: map[string]int64{}}
	SetRevocationLookup(shared.lookup)
	protected := RequireAuth(okHandler)
	token := tokenFor(t, "OPS")

	for i := 0; i < 5; i++ {
		require.Equal(t, http.StatusOK, serve(protected, "GET", "/api/v1/products", token))
	}
	assert.Equal(t, int32(1), atomic.LoadInt32(&shared.calls), "one lookup, then the cache answers")
}

func TestRevocation_LocalRevokeTakesEffectAtOnce(t *testing.T) {
	t.Setenv("JWT_SIGNING_KEY", "test-unit-signing-key-32-bytes!!")
	t.Setenv("AUTH_REQUIRED", "true")
	resetRevocationState(t)
	shared := &sharedRevocations{revoked: map[string]int64{}}
	SetRevocationLookup(shared.lookup)
	protected := RequireAuth(okHandler)
	token := tokenFor(t, "OPS")

	require.Equal(t, http.StatusOK, serve(protected, "GET", "/api/v1/products", token))
	RevokeTokenInMemory(token, time.Now().Add(time.Hour).Unix())
	assert.Equal(t, http.StatusUnauthorized, serve(protected, "GET", "/api/v1/products", token))
}

// If the shared store cannot be asked, the token is not trusted.
func TestRevocation_StoreFailureFailsClosed(t *testing.T) {
	t.Setenv("JWT_SIGNING_KEY", "test-unit-signing-key-32-bytes!!")
	t.Setenv("AUTH_REQUIRED", "true")
	resetRevocationState(t)
	shared := &sharedRevocations{revoked: map[string]int64{}, err: errors.New("db down")}
	SetRevocationLookup(shared.lookup)
	protected := RequireAuth(okHandler)

	assert.Equal(t, http.StatusServiceUnavailable, serve(protected, "GET", "/api/v1/products", tokenFor(t, "OPS")))
}
