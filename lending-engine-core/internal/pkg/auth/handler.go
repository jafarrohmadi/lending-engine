package auth

import (
	"context"
	"database/sql"
	"encoding/json"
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
}

func NewAuthHandler(db *sqlx.DB, log logger.ILogger) *AuthHandler {
	h := &AuthHandler{
		db:       db,
		log:      log,
		attempts: make(map[string][]time.Time),
	}
	if !strings.EqualFold(os.Getenv("APP_ENV"), "production") || strings.EqualFold(os.Getenv("SEED_DEMO_USERS"), "true") {
		h.seedDefaultUsers()
	}
	h.loadRevokedTokens()
	return h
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

func (h *AuthHandler) allowLoginAttempt(r *http.Request) bool {
	ip := r.Header.Get("X-Real-IP")
	if ip == "" {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err == nil {
			ip = host
		} else {
			ip = r.RemoteAddr
		}
	}
	now := time.Now()
	cutoff := now.Add(-1 * time.Minute)

	h.mu.Lock()
	defer h.mu.Unlock()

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
	newToken, err := middleware.SignJWT(middleware.AuthClaims{
		UserID:    claims.UserID,
		CompanyID: claims.CompanyID,
		Email:     claims.Email,
		Name:      claims.Name,
		Role:      claims.Role,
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
		middleware.RevokeTokenInMemory(rawToken, exp)
		_, _ = h.db.ExecContext(
			r.Context(),
			`INSERT INTO revoked_tokens (token_hash, expires_at) VALUES ($1, $2) ON CONFLICT (token_hash) DO NOTHING`,
			middleware.HashToken(rawToken),
			time.Unix(exp, 0),
		)
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "logged_out"})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
