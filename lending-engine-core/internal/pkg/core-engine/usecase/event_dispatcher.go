package usecase

import (
	"context"
	"fmt"

	"github.com/crediq/core/internal/pkg/core-engine/application/integration"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

func dispatchEvents(ctx context.Context, uow repository.UnitOfWork, mapper *integration.OutboxMapper, account *aggregate.CreditAccount) error {
	for _, domainEvt := range account.DrainEvents() {
		outboxEvt, err := mapper.MapEvent(domainEvt)
		if err != nil {
			return fmt.Errorf("failed to map domain event %T: %w", domainEvt, err)
		}
		if err := uow.OutboxRepo().Create(ctx, outboxEvt); err != nil {
			return fmt.Errorf("failed to save outbox event for %T: %w", domainEvt, err)
		}
	}
	return nil
}
