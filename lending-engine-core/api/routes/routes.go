package routes

import (
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/crediq/core/api/middleware"
	"github.com/crediq/core/pkg/contextdecorator"
	"github.com/crediq/core/pkg/logger"
)

const scalarHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>LendingEngine — API Reference</title>
  <style>body { margin: 0; }</style>
</head>
<body>
  <script
    id="api-reference"
    data-url="/docs/openapi.yaml"
    data-configuration='{"theme":"kepler","layout":"modern","persistAuth":true,"authentication":{"preferredSecurityScheme":"bearerAuth"},"defaultHttpClient":{"targetKey":"shell","clientKey":"curl"}}'
  ></script>
  <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
</body>
</html>`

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

	// Interactive Scalar API Reference + OpenAPI spec (enabled unless ENABLE_API_DOCS=false)
	if !strings.EqualFold(os.Getenv("ENABLE_API_DOCS"), "false") {
		r.Get("/docs/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/yaml")
			http.ServeFile(w, r, "docs/api-reference/openapi.yaml")
		})
		serveScalar := func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(scalarHTML))
		}
		r.Get("/docs", serveScalar)
		r.Get("/scalar", serveScalar)
	}

	return r
}

func NewV1Router(r *chi.Mux, log logger.ILogger, idempotencyStore middleware.IdempotencyStore) V1Router {
	v1 := chi.NewRouter()
	cd := contextdecorator.NewContextDecorator()
	v1.Use(middleware.RequireAuth)
	v1.Use(middleware.AuditLog(log))
	v1.Use(middleware.Tenant(cd))
	v1.Use(middleware.IdempotencyWithStore(cd, idempotencyStore))
	r.Mount("/api/v1", v1)
	return v1
}
