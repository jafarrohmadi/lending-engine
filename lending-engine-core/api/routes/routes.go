package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/crediq/core/api/middleware"
	"github.com/crediq/core/pkg/contextdecorator"
	"github.com/crediq/core/pkg/logger"
)

type V1Router chi.Router

func NewRouter(log logger.ILogger) *chi.Mux {
	r := chi.NewRouter()

	r.Use(chiMiddleware.Recoverer)
	r.Use(middleware.CORS)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger(log))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","service":"lending-engine-core"}`))
	})

	return r
}

func NewV1Router(r *chi.Mux, log logger.ILogger) V1Router {
	v1 := chi.NewRouter()
	cd := contextdecorator.NewContextDecorator()
	v1.Use(middleware.RequireAuth)
	v1.Use(middleware.AuditLog(log))
	v1.Use(middleware.Tenant(cd))
	v1.Use(middleware.Idempotency(cd))
	r.Mount("/api/v1", v1)
	return v1
}
