package middleware

import (
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/pkg/contextdecorator"
)

func Tenant(contextDecorator *contextdecorator.ContextDecorator) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			companyID := r.Header.Get(contextdecorator.CompanyIDHeaderKey)
			if companyID == "" {
				response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
				return
			}

			ctx := contextDecorator.SetCompanyIDCtx(r.Context(), companyID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
