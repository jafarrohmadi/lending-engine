//go:build integration

package integration

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/crediq/core/api/middleware"
	"github.com/crediq/core/api/routes"
	"github.com/crediq/core/config"
	"github.com/crediq/core/internal/pkg/auth"
	core_engine "github.com/crediq/core/internal/pkg/core-engine"
	"github.com/crediq/core/internal/pkg/idempotency"
	"github.com/crediq/core/internal/pkg/module"
	"github.com/crediq/core/pkg/logger"
)

// newTestRouter builds the application's real HTTP router (every module, middleware and route, as
// cmd/http wires them) on the test database. The Fx app is not started, so no server, relay or
// cleanup goroutine runs; RabbitMQ is absent (the relay treats a nil connection as disabled).
// Pointers in populate (for example *usecase.CalculateEODUsecase) are filled from the same graph.
func newTestRouter(t *testing.T, db *sqlx.DB, populate ...any) *chi.Mux {
	t.Helper()
	t.Setenv("JWT_SIGNING_KEY", "integration-signing-key-32-bytes!")
	t.Setenv("AUTH_REQUIRED", "true")
	t.Setenv("APP_ENV", "test")

	var mux *chi.Mux
	app := fx.New(
		fx.NopLogger,
		fx.Supply(&config.AppConfig{AppName: "integration", AppEnv: "test"}),
		logger.Module,
		fx.Supply(db),
		fx.Provide(func(db *sqlx.DB) sqlx.ExtContext { return db }), // as internal/app/database does
		fx.Provide(func() *amqp.Connection { return nil }),
		auth.Module,
		idempotency.Module,
		core_engine.Module,
		module.Module,
		fx.Provide(routes.NewRouter, routes.NewV1Router),
		fx.Populate(append([]any{&mux}, populate...)...),
	)
	require.NoError(t, app.Err())
	return mux
}

// client calls the router as one signed-in user of one company.
type client struct {
	t       *testing.T
	router  http.Handler
	token   string
	company string
}

func newClient(t *testing.T, router http.Handler, role, company string) *client {
	t.Helper()
	tok, err := middleware.SignJWT(middleware.AuthClaims{
		UserID: "it-" + strings.ToLower(role) + "-" + company, CompanyID: company, Role: role,
		Exp: time.Now().Add(time.Hour).Unix(),
	})
	require.NoError(t, err)
	return &client{t: t, router: router, token: tok, company: company}
}

var idemCounter int64

func (c *client) do(method, path, body string) (int, string) {
	var rdr io.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rdr)
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("X-Company-Id", c.company)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Idempotency-Key", fmt.Sprintf("it-%d", atomic.AddInt64(&idemCounter, 1)))
	rec := httptest.NewRecorder()
	c.router.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}
