package middleware

import (
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/pkg/contextdecorator"
)

func Idempotency(contextDecorator *contextdecorator.ContextDecorator) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost || r.Method == http.MethodPatch || r.Method == http.MethodPut || r.Method == http.MethodDelete {
				idempotencyKey := r.Header.Get(contextdecorator.IdempotencyKeyHeaderKey)
				if idempotencyKey == "" {
					response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
					return
				}

				ctx := contextDecorator.SetIdempotencyKeyCtx(r.Context(), idempotencyKey)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
