package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestJWTSignVerifyAndRevocation(t *testing.T) {
	t.Setenv("JWT_SIGNING_KEY", "test-unit-signing-key-32-bytes!!")

	claims := AuthClaims{
		UserID:    "usr-1",
		CompanyID: "comp-1",
		Email:     "admin" + "@crediq.id",
		Name:      "Admin",
		Role:      "ADMIN",
		Exp:       time.Now().Add(1 * time.Hour).Unix(),
	}

	token, err := SignJWT(claims)
	if err != nil {
		t.Fatalf("SignJWT failed: %v", err)
	}

	parsed, err := VerifyJWT(token)
	if err != nil {
		t.Fatalf("VerifyJWT failed: %v", err)
	}
	if parsed.UserID != "usr-1" || parsed.Role != "ADMIN" || parsed.CompanyID != "comp-1" {
		t.Fatalf("unexpected claims: %+v", parsed)
	}

	// Tampered token must fail
	if _, err := VerifyJWT(token + "x"); err == nil {
		t.Fatal("expected error for tampered token")
	}

	// Revocation must mark token revoked
	RevokeTokenInMemory(token, claims.Exp)
	if !IsTokenRevoked(token) {
		t.Fatal("expected token to be revoked")
	}
}

func TestRequireAuthAndRBAC(t *testing.T) {
	t.Setenv("JWT_SIGNING_KEY", "test-unit-signing-key-32-bytes!!")
	t.Setenv("AUTH_REQUIRED", "true")

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	protected := RequireAuth(okHandler)

	// 1. Missing token -> 401
	req := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
	rec := httptest.NewRecorder()
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rec.Code)
	}

	// 2. AUDITOR GET -> 200, AUDITOR POST -> 403
	auditorToken, _ := SignJWT(AuthClaims{
		UserID: "u-audit", CompanyID: "comp-a", Role: "AUDITOR", Exp: time.Now().Add(time.Hour).Unix(),
	})

	req = httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
	req.Header.Set("Authorization", "Bearer "+auditorToken)
	req.Header.Set("X-Company-Id", "comp-a")
	rec = httptest.NewRecorder()
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for AUDITOR GET, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/v1/products", nil)
	req.Header.Set("Authorization", "Bearer "+auditorToken)
	req.Header.Set("X-Company-Id", "comp-a")
	rec = httptest.NewRecorder()
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for AUDITOR POST, got %d", rec.Code)
	}

	// 3. Cross-tenant access by non-ADMIN -> 403
	req = httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
	req.Header.Set("Authorization", "Bearer "+auditorToken)
	req.Header.Set("X-Company-Id", "comp-b")
	rec = httptest.NewRecorder()
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-tenant access, got %d", rec.Code)
	}

	// 4. OPS allowed disbursement, blocked from write-off -> 403
	opsToken, _ := SignJWT(AuthClaims{
		UserID: "u-ops", CompanyID: "comp-a", Role: "OPS", Exp: time.Now().Add(time.Hour).Unix(),
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/credit-accounts/acc-1/disburse", nil)
	req.Header.Set("Authorization", "Bearer "+opsToken)
	req.Header.Set("X-Company-Id", "comp-a")
	rec = httptest.NewRecorder()
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for OPS disburse, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/v1/credit-accounts/acc-1/write-off", nil)
	req.Header.Set("Authorization", "Bearer "+opsToken)
	req.Header.Set("X-Company-Id", "comp-a")
	rec = httptest.NewRecorder()
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for OPS write-off, got %d", rec.Code)
	}

	// 5. ADMIN full access -> 200
	adminToken, _ := SignJWT(AuthClaims{
		UserID: "u-admin", CompanyID: "comp-a", Role: "ADMIN", Exp: time.Now().Add(time.Hour).Unix(),
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/credit-accounts/acc-1/write-off", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("X-Company-Id", "comp-b")
	rec = httptest.NewRecorder()
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for ADMIN write-off, got %d", rec.Code)
	}
}

func TestCORSProductionWhitelist(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://ops.lending.com")

	h := CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Allowed origin
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/products", nil)
	req.Header.Set("Origin", "https://ops.lending.com")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "https://ops.lending.com" {
		t.Fatalf("expected 204 and allowed origin, got %d (%s)", rec.Code, rec.Header().Get("Access-Control-Allow-Origin"))
	}

	// Disallowed origin in production -> 403
	req = httptest.NewRequest(http.MethodOptions, "/api/v1/products", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for disallowed origin in prod, got %d", rec.Code)
	}
}
