package idempotency

import (
	"context"
	"fmt"
	"time"

	"github.com/crediq/core/api/middleware"
	"github.com/crediq/core/pkg/logger"
	"go.uber.org/fx"
)

const (
	// Keys are kept long enough for any realistic client retry window.
	retention       = 24 * time.Hour
	cleanupInterval = time.Hour
)

// Module provides the Postgres idempotency store and a background cleanup of old keys.
var Module = fx.Options(
	fx.Provide(
		NewPostgresStore,
		func(s *PostgresStore) middleware.IdempotencyStore { return s },
	),
	fx.Invoke(startCleanup),
)

func startCleanup(lifecycle fx.Lifecycle, store *PostgresStore, log logger.ILogger) {
	stop := make(chan struct{})
	lifecycle.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				ticker := time.NewTicker(cleanupInterval)
				defer ticker.Stop()
				for {
					select {
					case <-stop:
						return
					case <-ticker.C:
						n, err := store.DeleteOlderThan(context.Background(), retention)
						if err != nil {
							log.Error(context.Background(), fmt.Sprintf("idempotency cleanup failed: %v", err))
						} else if n > 0 {
							log.Info(context.Background(), fmt.Sprintf("idempotency cleanup removed %d old keys", n))
						}
					}
				}
			}()
			return nil
		},
		OnStop: func(context.Context) error {
			close(stop)
			return nil
		},
	})
}
