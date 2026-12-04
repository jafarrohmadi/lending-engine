package module

import (
	"context"
	"fmt"
	"time"

	"github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/crediq/core/pkg/logger"
	"go.uber.org/fx"
)

const webhookWorkerInterval = 10 * time.Second

// WebhookWorker delivers pending events to registered webhook endpoints. It is started by the
// HTTP server so webhooks work in a deployment that runs only that process. The consumer process
// runs the same loop; both are safe together because the usecase claims rows with SKIP LOCKED.
var WebhookWorker = fx.Invoke(startWebhookWorker)

func startWebhookWorker(lifecycle fx.Lifecycle, uc usecase.ProcessOutboxUsecase, log logger.ILogger) {
	stop := make(chan struct{})
	lifecycle.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				ticker := time.NewTicker(webhookWorkerInterval)
				defer ticker.Stop()
				for {
					select {
					case <-stop:
						return
					case <-ticker.C:
						if err := uc.Execute(context.Background()); err != nil {
							log.Error(context.Background(), fmt.Sprintf("Webhook delivery run failed: %v", err))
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
