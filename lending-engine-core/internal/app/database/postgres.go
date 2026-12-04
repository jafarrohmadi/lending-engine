package database

import (
	"context"
	"fmt"
	"os"

	"github.com/crediq/core/config"
	"github.com/crediq/core/pkg/logger"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(
		NewPostgresDatabase,
		func(db *sqlx.DB) sqlx.ExtContext {
			return db
		},
	),
)

func NewPostgresDatabase(lifecycle fx.Lifecycle, cfg *config.AppConfig, log logger.ILogger) (*sqlx.DB, error) {
	sslMode := os.Getenv("DB_SSLMODE")
	if sslMode == "" {
		sslMode = "disable"
	}
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		sslMode,
	)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Error(context.Background(), fmt.Sprintf("Failed to connect to database: %v", err))
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	log.Info(context.Background(), "Successfully connected to PostgreSQL database")
	lifecycle.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			log.Info(ctx, "Closing PostgreSQL connection pool")
			return db.Close()
		},
	})
	return db, nil
}
