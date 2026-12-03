package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/crediq/core/pkg/logger"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

// AuditLog emits structured compliance audit trails for every state-changing /api/v1 call.
func AuditLog(log logger.ILogger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}

			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)

			userID := "anonymous"
			role := "NONE"
			if claims, ok := GetAuthClaims(r.Context()); ok {
				userID = claims.UserID
				role = claims.Role
			}

			log.Info(
				r.Context(),
				fmt.Sprintf(
					"AUDIT method=%s path=%s status=%d user=%s role=%s company=%s idempotency=%s duration_ms=%d",
					r.Method,
					r.URL.Path,
					rec.status,
					userID,
					role,
					r.Header.Get("X-Company-Id"),
					r.Header.Get("X-Idempotency-Key"),
					time.Since(start).Milliseconds(),
				),
			)
		})
	}
}
