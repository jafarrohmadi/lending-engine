package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/crediq/core/api/middleware"
	"github.com/crediq/core/pkg/logger"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"go.uber.org/fx"
	"golang.org/x/crypto/bcrypt"
)

var Module = fx.Options(
	fx.Provide(NewAuthHandler),
	fx.Invoke(registerAuthRoutes),
	fx.Invoke(startRevokedTokenCleanup),
)

type UserRow struct {
	ID           string `db:"id" json:"id"`
	CompanyID    string `db:"company_id" json:"company_id"`
	Email        string `db:"email" json:"email"`
	Name         string `db:"name" json:"name"`
	PasswordHash string `db:"password_hash" json:"-"`
	Role         string `db:"role" json:"role"`
	Status       string `db:"status" json:"status"`
}

type AuthHandler struct {
	db       *sqlx.DB
	log      logger.ILogger
	mu       sync.Mutex
	attempts map[string][]time.Time
	// lastPrune is when idle login buckets were last dropped; now is the clock (nil means time.Now).
	lastPrune time.Time
	now       func() time.Time
}

// NewAuthHandler fails, and so stops the application from starting, when production would seed
// demo users with the well-known password (F-12).
func NewAuthHandler(db *sqlx.DB, log logger.ILogger) (*AuthHandler, error) {
	seed, err := demoSeeding()
	if err != nil {
		return nil, err
	}
	h := &AuthHandler{
		db:       db,
		log:      log,
		attempts: make(map[string][]time.Time),
	}
	if seed {
		h.seedDefaultUsers()
	}
	h.loadRevokedTokens()
	// Revocations made on any instance are visible to this one through the database.
	middleware.SetRevocationLookup(h.lookupRevoked)
	return h, nil
}

// demoSeeding reports whether the demo users are seeded: always outside production, and in
// production only with SEED_DEMO_USERS=true. In production that requires DEMO_USER_PASS to be a
// secret: with it unset or set to the well-known value anyone who has read the repository could
// sign in as ADMIN, so it is an error.
func demoSeeding() (bool, error) {
	if !strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		return true, nil
	}
	if !strings.EqualFold(os.Getenv("SEED_DEMO_USERS"), "true") {
		return false, nil
	}
	if usesWellKnownDemoPassword() {
		return false, errors.New("refusing to start: SEED_DEMO_USERS=true in production with DEMO_USER_PASS unset or set to the well-known default. Set DEMO_USER_PASS to a secret value, or set SEED_DEMO_USERS=false")
	}
	return true, nil
}

func (h *AuthHandler) loadRevokedTokens() {
	var rows []struct {
		TokenHash string    `db:"token_hash"`
		ExpiresAt time.Time `db:"expires_at"`
	}
	err := h.db.SelectContext(
		context.Background(),
		&rows,
		`SELECT token_hash, expires_at FROM revoked_tokens WHERE expires_at > CURRENT_TIMESTAMP`,
	)
	if err != nil {
		return
	}
	for _, row := range rows {
		middleware.RevokeTokenHashInMemory(row.TokenHash, row.ExpiresAt.Unix())
	}
}

const (
	wellKnownDemoPassword = "lending123"
	minPasswordLength     = 8
)

func usesWellKnownDemoPassword() bool {
	p := os.Getenv("DEMO_USER_PASS")
	return p == "" || p == wellKnownDemoPassword
}

// lookupRevoked asks the database whether a token hash was revoked (by any instance).
func (h *AuthHandler) lookupRevoked(ctx context.Context, tokenHash string) (bool, int64, error) {
	var expiresAt time.Time
	err := h.db.GetContext(ctx, &expiresAt,
		`SELECT expires_at FROM revoked_tokens WHERE token_hash = $1 AND expires_at > CURRENT_TIMESTAMP`, tokenHash)
	if err == sql.ErrNoRows {
		return false, 0, nil
	}
	if err != nil {
		return false, 0, err
	}
	return true, expiresAt.Unix(), nil
}

// startRevokedTokenCleanup removes revocations whose tokens have expired anyway.
func startRevokedTokenCleanup(lifecycle fx.Lifecycle, h *AuthHandler) {
	stop := make(chan struct{})
	lifecycle.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				ticker := time.NewTicker(time.Hour)
				defer ticker.Stop()
				for {
					select {
					case <-stop:
						return
					case <-ticker.C:
						if _, err := h.db.ExecContext(context.Background(), `DELETE FROM revoked_tokens WHERE expires_at < CURRENT_TIMESTAMP`); err != nil {
							h.log.Error(context.Background(), fmt.Sprintf("revoked token cleanup failed: %v", err))
						}
					}
				}
			}()
			return nil
		},
		OnStop: func(context.Context) error {
			close(stop)
			return nil
		},
	})
}

// clientIP is the address used to rate limit logins. X-Real-IP is only believed when the request
// came from a trusted proxy (a loopback or private-network peer, or one listed in
// TRUSTED_PROXY_CIDRS). From anyone else the header is ignored, so a client cannot choose its
// own bucket by sending it.
func clientIP(r *http.Request) string {
	remote, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		remote = r.RemoteAddr
	}
	if isTrustedProxy(remote) {
		if forwarded := strings.TrimSpace(r.Header.Get("X-Real-IP")); forwarded != "" {
			return forwarded
		}
	}
	return remote
}

func isTrustedProxy(host string) bool {
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() {
		return true
	}
	for _, cidr := range strings.Split(os.Getenv("TRUSTED_PROXY_CIDRS"), ",") {
		cidr = strings.TrimSpace(cidr)
		if cidr == "" {
			continue
		}
		if _, network, err := net.ParseCIDR(cidr); err == nil && network.Contains(ip) {
			return true
		}
	}
	return false
}

func (h *AuthHandler) allowLoginAttempt(r *http.Request) bool {
	ip := clientIP(r)
	now := time.Now()
	if h.now != nil {
		now = h.now()
	}
	cutoff := now.Add(-1 * time.Minute)

	h.mu.Lock()
	defer h.mu.Unlock()

	// Once a minute, drop the buckets of clients with no attempt inside the window, so the map
	// does not keep every address that ever tried to log in.
	if now.Sub(h.lastPrune) >= time.Minute {
		for key, times := range h.attempts {
			if len(times) == 0 || !times[len(times)-1].After(cutoff) {
				delete(h.attempts, key)
			}
		}
		h.lastPrune = now
	}

	var recent []time.Time
	for _, t := range h.attempts[ip] {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	if len(recent) >= 10 {
		h.attempts[ip] = recent
		return false
	}
	h.attempts[ip] = append(recent, now)
	return true
}

func (h *AuthHandler) seedDefaultUsers() {
	defaultPass := os.Getenv("DEMO_USER_PASS")
	if defaultPass == "" {
		defaultPass = "lending123"
	}
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(defaultPass), bcrypt.DefaultCost)
	if err != nil {
		return
	}
	hash := string(hashBytes)
	companyID := "00000000-0000-0000-0000-000000000001"

	domain := "crediq.id"
	seeds := []struct {
		id, handle, name, role string
	}{
		{"usr-admin-01", "admin", "System Admin", "ADMIN"},
		{"usr-ops-01", "ops", "Loan Operations", "OPS"},
		{"usr-risk-01", "risk", "Credit Risk Officer", "RISK"},
		{"usr-audit-01", "auditor", "Internal Auditor", "AUDITOR"},
	}

	for _, u := range seeds {
		email := u.handle + "@" + domain
		_, _ = h.db.ExecContext(
			context.Background(),
			`INSERT INTO users (id, company_id, email, name, password_hash, role, status)
			 VALUES ($1, $2, $3, $4, $5, $6, 'ACTIVE')
			 ON CONFLICT (email) DO NOTHING`,
			u.id, companyID, email, u.name, hash, u.role,
		)
	}
}

func registerAuthRoutes(r *chi.Mux, h *AuthHandler) {
	r.Post("/api/v1/auth/login", h.HandleLogin)
	r.With(middleware.RequireAuth).Post("/api/v1/auth/register", h.HandleRegister)
	r.With(middleware.RequireAuth).Get("/api/v1/auth/me", h.HandleMe)
	r.With(middleware.RequireAuth).Post("/api/v1/auth/refresh", h.HandleRefresh)
	r.With(middleware.RequireAuth).Post("/api/v1/auth/logout", h.HandleLogout)
}

func (h *AuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if !h.allowLoginAttempt(r) {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "too many login attempts, please retry in 1 minute"})
		return
	}
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
		return
	}

	var user UserRow
	err := h.db.GetContext(
		r.Context(),
		&user,
		`SELECT id, company_id, email, name, password_hash, role, status FROM users WHERE LOWER(email) = LOWER($1) AND status = 'ACTIVE'`,
		strings.TrimSpace(req.Email),
	)
	if err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid credentials"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "failed to query user"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid credentials"})
		return
	}

	token, err := middleware.SignJWT(middleware.AuthClaims{
		UserID:    user.ID,
		CompanyID: user.CompanyID,
		Email:     user.Email,
		Name:      user.Name,
		Role:      user.Role,
		Exp:       time.Now().Add(24 * time.Hour).Unix(),
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "failed to sign token"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  user,
	})
}

func (h *AuthHandler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	if claims, ok := middleware.GetAuthClaims(r.Context()); !ok || claims.Role != "ADMIN" {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "only ADMIN role can register new users"})
		return
	}
	var req struct {
		CompanyID string `json:"company_id"`
		Email     string `json:"email"`
		Name      string `json:"name"`
		Password  string `json:"password"`
		Role      string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Email == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "email and password are required"})
		return
	}
	if len(req.Password) < minPasswordLength {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "password must be at least 8 characters"})
		return
	}
	if req.CompanyID == "" {
		req.CompanyID = "00000000-0000-0000-0000-000000000001"
	}
	role := strings.ToUpper(strings.TrimSpace(req.Role))
	if role != "ADMIN" && role != "OPS" && role != "RISK" && role != "AUDITOR" {
		role = "OPS"
	}
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "hash error"})
		return
	}

	id := "usr-" + uuid.New().String()[:8]
	_, err = h.db.ExecContext(
		r.Context(),
		`INSERT INTO users (id, company_id, email, name, password_hash, role, status)
		 VALUES ($1, $2, $3, $4, $5, $6, 'ACTIVE')`,
		id, req.CompanyID, strings.TrimSpace(req.Email), strings.TrimSpace(req.Name), string(hashBytes), role,
	)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "user already exists or invalid company_id"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":         id,
		"company_id": req.CompanyID,
		"email":      req.Email,
		"name":       req.Name,
		"role":       role,
	})
}

func (h *AuthHandler) HandleMe(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetAuthClaims(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthenticated"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": claims})
}

func (h *AuthHandler) HandleRefresh(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetAuthClaims(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthenticated"})
		return
	}
	// Re-validate user status, role, and company_id against the database so suspended
	// or demoted users cannot retain stale privileges by refreshing tokens.
	var user UserRow
	if h.db != nil {
		err := h.db.GetContext(r.Context(), &user,
			`SELECT id, company_id, email, name, role, status FROM users WHERE id = $1`,
			claims.UserID,
		)
		if err != nil || user.Status != "ACTIVE" {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "account is inactive or no longer exists"})
			return
		}
	} else {
		user = UserRow{
			ID:        claims.UserID,
			CompanyID: claims.CompanyID,
			Email:     claims.Email,
			Name:      claims.Name,
			Role:      claims.Role,
			Status:    "ACTIVE",
		}
	}
	newToken, err := middleware.SignJWT(middleware.AuthClaims{
		UserID:    user.ID,
		CompanyID: user.CompanyID,
		Email:     user.Email,
		Name:      user.Name,
		Role:      user.Role,
		Exp:       time.Now().Add(24 * time.Hour).Unix(),
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "failed to refresh token"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": newToken})
}

func (h *AuthHandler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	rawToken := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	claims, _ := middleware.GetAuthClaims(r.Context())
	exp := time.Now().Add(24 * time.Hour).Unix()
	if claims != nil && claims.Exp > 0 {
		exp = claims.Exp
	}
	if rawToken != "" {
		// Store the revocation first: if it only existed in this process's memory, other
		// instances (and this one after a restart) would keep accepting the token.
		_, err := h.db.ExecContext(
			r.Context(),
			`INSERT INTO revoked_tokens (token_hash, expires_at) VALUES ($1, $2) ON CONFLICT (token_hash) DO NOTHING`,
			middleware.HashToken(rawToken),
			time.Unix(exp, 0),
		)
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "could not record the logout, please try again"})
			return
		}
		middleware.RevokeTokenInMemory(rawToken, exp)
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "logged_out"})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
