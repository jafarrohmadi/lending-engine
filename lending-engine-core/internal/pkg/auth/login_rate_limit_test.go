package auth

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// login sends a body the handler rejects before touching the database, so a 400 means "allowed
// by the limiter" and a 429 means "limited".
func login(h *AuthHandler, remote, realIP string) int {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader("{"))
	req.RemoteAddr = remote
	if realIP != "" {
		req.Header.Set("X-Real-IP", realIP)
	}
	rec := httptest.NewRecorder()
	h.HandleLogin(rec, req)
	return rec.Code
}

// security-fixes 5.6: 10 attempts per client per minute, then 429; the window slides.
func TestLoginRateLimit(t *testing.T) {
	clock := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	h := &AuthHandler{attempts: map[string][]time.Time{}, now: func() time.Time { return clock }}

	for i := 0; i < 10; i++ {
		if got := login(h, "203.0.113.7:5000", ""); got != http.StatusBadRequest {
			t.Fatalf("attempt %d: got %d, want 400 (allowed)", i+1, got)
		}
	}
	if got := login(h, "203.0.113.7:5000", ""); got != http.StatusTooManyRequests {
		t.Fatalf("11th attempt: got %d, want 429", got)
	}
	if got := login(h, "203.0.113.8:5000", ""); got != http.StatusBadRequest {
		t.Fatalf("another client: got %d, want 400", got)
	}

	// A public client cannot pick a fresh bucket with X-Real-IP.
	if got := login(h, "203.0.113.7:5001", "198.51.100.1"); got != http.StatusTooManyRequests {
		t.Fatalf("spoofed X-Real-IP from a public peer: got %d, want 429", got)
	}
	// Behind the trusted proxy each real client has its own bucket.
	for i := 0; i < 10; i++ {
		login(h, "10.0.0.2:443", "198.51.100.1")
	}
	if got := login(h, "10.0.0.2:443", "198.51.100.1"); got != http.StatusTooManyRequests {
		t.Fatalf("proxied client over the limit: got %d, want 429", got)
	}
	if got := login(h, "10.0.0.2:443", "198.51.100.2"); got != http.StatusBadRequest {
		t.Fatalf("another proxied client: got %d, want 400", got)
	}

	clock = clock.Add(61 * time.Second)
	if got := login(h, "203.0.113.7:5000", ""); got != http.StatusBadRequest {
		t.Fatalf("after the window: got %d, want 400", got)
	}
}

// Buckets of clients that stopped trying are dropped, so the map does not grow with every address
// that ever tried to log in.
func TestLoginRateLimit_ForgetsIdleClients(t *testing.T) {
	clock := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	h := &AuthHandler{attempts: map[string][]time.Time{}, now: func() time.Time { return clock }}
	for i := 0; i < 5000; i++ {
		login(h, fmt.Sprintf("203.0.%d.%d:1", i/250, i%250), "")
	}
	clock = clock.Add(2 * time.Minute)
	login(h, "192.0.2.1:1", "")

	h.mu.Lock()
	n := len(h.attempts)
	h.mu.Unlock()
	if n > 1 {
		t.Fatalf("%d buckets kept after every other client went idle, want 1", n)
	}
}
