package middleware

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/crediq/core/pkg/contextdecorator"
)

var (
	revokedMu     sync.RWMutex
	revokedTokens = map[string]int64{}
)

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func RevokeTokenInMemory(token string, exp int64) {
	revokedMu.Lock()
	defer revokedMu.Unlock()
	revokedTokens[HashToken(token)] = exp
	forgetNotRevoked(token)
}

func RevokeTokenHashInMemory(tokenHash string, exp int64) {
	revokedMu.Lock()
	defer revokedMu.Unlock()
	revokedTokens[tokenHash] = exp
}

func IsTokenRevoked(token string) bool {
	revokedMu.RLock()
	defer revokedMu.RUnlock()
	exp, exists := revokedTokens[HashToken(token)]
	if !exists {
		return false
	}
	return exp == 0 || time.Now().Unix() <= exp
}

// RevocationLookup asks the shared store (the database) whether a token was revoked, possibly by
// another instance. It returns the revocation's expiry as a unix time when it was.
type RevocationLookup func(ctx context.Context, tokenHash string) (revoked bool, expiresAt int64, err error)

// negativeRevocationTTL is how long "not revoked" is trusted before the store is asked again.
// It is the longest a logout on one instance can take to be noticed by another.
const negativeRevocationTTL = 30 * time.Second

var (
	lookupMu         sync.RWMutex
	revocationLookup RevocationLookup

	notRevokedMu    sync.Mutex
	notRevokedUntil = map[string]time.Time{}
)

// SetRevocationLookup installs the shared revocation check used by RequireAuth.
func SetRevocationLookup(fn RevocationLookup) {
	lookupMu.Lock()
	defer lookupMu.Unlock()
	revocationLookup = fn
}

// tokenRevoked reports whether the token was revoked, on this instance or any other.
// An error means the shared store could not be reached.
func tokenRevoked(ctx context.Context, token string) (bool, error) {
	if IsTokenRevoked(token) {
		return true, nil
	}

	lookupMu.RLock()
	lookup := revocationLookup
	lookupMu.RUnlock()
	if lookup == nil {
		return false, nil
	}

	hash := HashToken(token)
	now := time.Now()
	notRevokedMu.Lock()
	until, cached := notRevokedUntil[hash]
	notRevokedMu.Unlock()
	if cached && now.Before(until) {
		return false, nil
	}

	revoked, exp, err := lookup(ctx, hash)
	if err != nil {
		return false, err
	}
	if revoked {
		RevokeTokenHashInMemory(hash, exp)
		return true, nil
	}

	notRevokedMu.Lock()
	if len(notRevokedUntil) > 10000 {
		for h, u := range notRevokedUntil {
			if now.After(u) {
				delete(notRevokedUntil, h)
			}
		}
	}
	notRevokedUntil[hash] = now.Add(negativeRevocationTTL)
	notRevokedMu.Unlock()
	return false, nil
}

// forgetNotRevoked drops the cached "not revoked" answer. Used when this instance revokes a token.
func forgetNotRevoked(token string) {
	notRevokedMu.Lock()
	delete(notRevokedUntil, HashToken(token))
	notRevokedMu.Unlock()
}

type authCtxKey string

const claimsContextKey authCtxKey = "auth_claims"

type AuthClaims struct {
	UserID    string `json:"sub"`
	CompanyID string `json:"company_id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Role      string `json:"role"` // ADMIN | OPS | RISK | AUDITOR
	Exp       int64  `json:"exp"`
}

func jwtSigningKey() ([]byte, error) {
	if s := os.Getenv("JWT_SIGNING_KEY"); s != "" {
		return []byte(s), nil
	}
	if strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		return nil, errors.New("JWT_SIGNING_KEY must be set in production")
	}
	return []byte("lending-engine-dev-signing-key-change-in-prod"), nil
}

func SignJWT(claims AuthClaims) (string, error) {
	key, err := jwtSigningKey()
	if err != nil {
		return "", err
	}
	headerJSON := []byte(`{"alg":"HS256","typ":"JWT"}`)
	payloadJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	encHeader := base64.RawURLEncoding.EncodeToString(headerJSON)
	encPayload := base64.RawURLEncoding.EncodeToString(payloadJSON)
	signingInput := encHeader + "." + encPayload

	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(signingInput))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	return signingInput + "." + sig, nil
}

func VerifyJWT(token string) (*AuthClaims, error) {
	key, err := jwtSigningKey()
	if err != nil {
		return nil, err
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed token")
	}

	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(signingInput))
	expectedSig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expectedSig), []byte(parts[2])) {
		return nil, errors.New("invalid signature")
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, err
	}

	var claims AuthClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, err
	}
	if claims.Exp > 0 && time.Now().Unix() > claims.Exp {
		return nil, errors.New("token expired")
	}
	return &claims, nil
}

// WithAuthClaims returns a context that carries the authenticated claims. RequireAuth uses it
// after verifying a token; tests use it to act as a given user.
func WithAuthClaims(ctx context.Context, claims *AuthClaims) context.Context {
	return context.WithValue(ctx, claimsContextKey, claims)
}

func GetAuthClaims(ctx context.Context) (*AuthClaims, bool) {
	c, ok := ctx.Value(claimsContextKey).(*AuthClaims)
	return c, ok
}

func writeAuthError(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": msg,
		},
	})
}

// RequireAuth validates Bearer JWT, enforces cross-tenant isolation, and checks RBAC.
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authRequired := authIsRequired()
		authHeader := r.Header.Get("Authorization")

		if authHeader == "" {
			if authRequired {
				writeAuthError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing Authorization Bearer token")
				return
			}
			next.ServeHTTP(w, r)
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			writeAuthError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authorization header must use Bearer scheme")
			return
		}

		rawToken := strings.TrimPrefix(authHeader, "Bearer ")
		revoked, err := tokenRevoked(r.Context(), rawToken)
		if err != nil {
			// Cannot tell whether the token was revoked. Do not guess in favour of access.
			writeAuthError(w, http.StatusServiceUnavailable, "AUTH_UNAVAILABLE", "Cannot verify the token right now. Retry shortly.")
			return
		}
		if revoked {
			writeAuthError(w, http.StatusUnauthorized, "TOKEN_REVOKED", "Token has been revoked — please sign in again")
			return
		}

		claims, err := VerifyJWT(rawToken)
		if err != nil {
			writeAuthError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired JWT token")
			return
		}

		// Cross-tenant isolation: non-ADMIN tokens cannot access another company's X-Company-Id
		headerCompanyID := r.Header.Get("X-Company-Id")
		if headerCompanyID == "" && claims.CompanyID != "" {
			r.Header.Set("X-Company-Id", claims.CompanyID)
		} else if headerCompanyID != "" && claims.Role != "ADMIN" && headerCompanyID != claims.CompanyID {
			writeAuthError(w, http.StatusForbidden, "CROSS_TENANT_FORBIDDEN", "Token company_id does not match X-Company-Id header")
			return
		}

		// Role-Based Access Control (Authorization)
		if !isAuthorized(claims.Role, r.Method, r.URL.Path) {
			writeAuthError(w, http.StatusForbidden, "FORBIDDEN", "Role "+claims.Role+" is not authorized for this action")
			return
		}

		ctx := WithAuthClaims(r.Context(), claims)
		// Ledger writes record this user as the author (F-23).
		ctx = contextdecorator.NewContextDecorator().SetUserIDCtx(ctx, claims.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// authIsRequired is true unless authentication was switched off on purpose. Leaving AUTH_REQUIRED
// unset means "required"; only AUTH_REQUIRED=false turns it off, and never in production.
func authIsRequired() bool {
	if strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		return true
	}
	return !strings.EqualFold(strings.TrimSpace(os.Getenv("AUTH_REQUIRED")), "false")
}

// pathSegments splits a request path into cleaned segments, so "/api/v1//credit-accounts/x/"
// and "/api/v1/credit-accounts/x" are read the same way.
func pathSegments(requestPath string) []string {
	cleaned := path.Clean("/" + requestPath)
	return strings.Split(strings.Trim(cleaned, "/"), "/")
}

// hasSegment reports whether any whole path segment equals one of names. Matching whole
// segments (not substrings) means an id such as "freeze-me" cannot pass for the "freeze" action.
func hasSegment(segments []string, names ...string) bool {
	for _, seg := range segments {
		for _, name := range names {
			if seg == name {
				return true
			}
		}
	}
	return false
}

// isSelfServiceAuthAction is true for .../auth/logout and .../auth/refresh.
func isSelfServiceAuthAction(segments []string) bool {
	n := len(segments)
	return n >= 2 && segments[n-2] == "auth" && (segments[n-1] == "logout" || segments[n-1] == "refresh")
}

func isAuthorized(role, method, requestPath string) bool {
	if role == "ADMIN" {
		return true
	}
	if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
		return true
	}
	segments := pathSegments(requestPath)

	// Signing out and refreshing your own token are open to every signed-in role. Without this
	// RISK and AUDITOR users could not log out, so their tokens could never be revoked.
	if isSelfServiceAuthAction(segments) {
		return true
	}

	if role == "AUDITOR" {
		return false
	}

	if role == "RISK" {
		return hasSegment(segments, "freeze", "unfreeze", "write-off", "restructure", "collections")
	}

	if role == "OPS" {
		// "auth/register" is two segments in a row.
		registersUsers := false
		for i := 0; i+1 < len(segments); i++ {
			if segments[i] == "auth" && segments[i+1] == "register" {
				registersUsers = true
			}
		}
		if registersUsers || hasSegment(segments, "write-off", "companies", "webhooks", "funding") {
			return false
		}
		return true
	}

	return false
}
