package middleware

import (
	"net/http"

	"github.com/crediq/core/pkg/contextdecorator"
)

// RequestID is a middleware that injects a request ID into the context of each request.
func RequestID(next http.Handler) http.Handler {
	decorator := contextdecorator.NewContextDecorator()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// 1. Get or set Correlation ID from header
		correlationID := r.Header.Get(contextdecorator.CorrelationIDHeaderKey)
		if correlationID != "" {
			ctx = decorator.SetCorrelationIDCtx(ctx, correlationID)
		} else {
			ctx, _ = decorator.GetOrSetCorrelationID(ctx)
		}

		// 2. Get or set Request ID from header
		requestID := r.Header.Get(contextdecorator.RequestIDHeaderKey)
		if requestID != "" {
			ctx = decorator.SetRequestIDCtx(ctx, requestID)
		} else {
			ctx, _ = decorator.GetOrSetRequestID(ctx)
		}

		// 3. Inject back into response headers for traceability
		w.Header().Set(contextdecorator.CorrelationIDHeaderKey, decorator.GetCorrelationIDCtx(ctx))
		w.Header().Set(contextdecorator.RequestIDHeaderKey, decorator.GetRequestIDCtx(ctx))

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
