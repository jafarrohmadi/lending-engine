package main

import (
	"go.uber.org/fx"

	"github.com/crediq/core/api/routes"
	"github.com/crediq/core/config"
	"github.com/crediq/core/internal/app/database"
	"github.com/crediq/core/internal/app/rabbitmq"
	"github.com/crediq/core/internal/app/server"
	"github.com/crediq/core/pkg/logger"

	"github.com/crediq/core/internal/pkg/auth"
	core_engine "github.com/crediq/core/internal/pkg/core-engine"
	"github.com/crediq/core/internal/pkg/idempotency"
	"github.com/crediq/core/internal/pkg/module"
)

func main() {
	app := fx.New(
		// Core Infrastructure
		config.Module,
		logger.Module,
		database.Module,
		rabbitmq.Module,

		// Domain Modules
		auth.Module,
		idempotency.Module,
		core_engine.Module,
		module.Module,
		module.WebhookWorker,

		// HTTP Router & Server Lifecycle
		fx.Provide(
			routes.NewRouter,
			routes.NewV1Router,
		),
		server.Module,
	)

	app.Run()
}
