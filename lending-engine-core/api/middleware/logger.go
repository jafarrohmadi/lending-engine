package middleware

import (
	"net/http"
	"time"

	"github.com/crediq/core/pkg/contextdecorator"
	"github.com/crediq/core/pkg/logger"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
)

// Logger is a middleware that logs the start and end of each request, along
// with some useful data about what was requested, what the response status was,
// and how long it took to return.
func Logger(log logger.ILogger) func(next http.Handler) http.Handler {
	decorator := contextdecorator.NewContextDecorator()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			t1 := time.Now()

			defer func() {
				requestID := decorator.GetRequestIDCtx(r.Context())
				correlationID := decorator.GetCorrelationIDCtx(r.Context())

				log.Info(r.Context(), "Served",
					zap.String("proto", r.Proto),
					zap.String("path", r.URL.Path),
					zap.String("method", r.Method),
					zap.Duration("lat", time.Since(t1)),
					zap.Int("status", ww.Status()),
					zap.Int("size", ww.BytesWritten()),
					zap.String("reqId", requestID),
					zap.String("corrId", correlationID),
				)
			}()

			next.ServeHTTP(ww, r)
		})
	}
}
