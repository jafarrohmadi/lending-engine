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
	"strings"
	"sync"
	"time"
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
		authRequired := strings.EqualFold(os.Getenv("AUTH_REQUIRED"), "true") ||
			strings.EqualFold(os.Getenv("APP_ENV"), "production")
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
		if IsTokenRevoked(rawToken) {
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
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func isAuthorized(role, method, path string) bool {
	if role == "ADMIN" {
		return true
	}
	if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
		return true
	}
	if role == "AUDITOR" {
		return false
	}
	if role == "RISK" {
		return strings.Contains(path, "/freeze") ||
			strings.Contains(path, "/unfreeze") ||
			strings.Contains(path, "/write-off") ||
			strings.Contains(path, "/restructure") ||
			strings.Contains(path, "/collections")
	}
	if role == "OPS" {
		if strings.Contains(path, "/write-off") ||
			strings.Contains(path, "/companies") ||
			strings.Contains(path, "/webhooks") ||
			strings.Contains(path, "/funding") ||
			strings.Contains(path, "/auth/register") {
			return false
		}
		return true
	}
	return false
}
