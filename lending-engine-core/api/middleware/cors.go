package middleware

import (
	"net/http"
	"os"
	"strings"
)

// CORS enables cross-origin requests with production origin whitelisting via CORS_ALLOWED_ORIGINS.
func CORS(next http.Handler) http.Handler {
	allowedRaw := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS"))
	isProd := strings.EqualFold(os.Getenv("APP_ENV"), "production")

	allowedSet := map[string]bool{}
	if allowedRaw != "" {
		for _, o := range strings.Split(allowedRaw, ",") {
			trimmed := strings.TrimSpace(o)
			if trimmed != "" {
				allowedSet[trimmed] = true
			}
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allowOrigin := ""

		if len(allowedSet) > 0 {
			if allowedSet[origin] {
				allowOrigin = origin
			}
		} else if !isProd {
			if origin != "" {
				allowOrigin = origin
			} else {
				allowOrigin = "*"
			}
		}

		if allowOrigin != "" {
			w.Header().Set("Access-Control-Allow-Origin", allowOrigin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-Company-Id, X-Idempotency-Key, X-Request-Id, X-Correlation-Id")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Max-Age", "300")
		}

		if r.Method == http.MethodOptions {
			if allowOrigin == "" && isProd {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
