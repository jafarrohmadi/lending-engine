package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/crediq/core/config"
	"github.com/crediq/core/pkg/logger"
	"github.com/go-chi/chi/v5"
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Invoke(StartHTTPServer),
)

func StartHTTPServer(lifecycle fx.Lifecycle, router *chi.Mux, cfg *config.AppConfig, log logger.ILogger) {
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.HttpPort),
		Handler: router,
	}

	lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info(context.Background(), fmt.Sprintf("Starting HTTP server on port %d", cfg.HttpPort))
			go func() {
				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					log.Fatal(context.Background(), fmt.Sprintf("Server failed: %v", err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info(context.Background(), "Stopping HTTP server")
			return srv.Shutdown(ctx)
		},
	})
}
