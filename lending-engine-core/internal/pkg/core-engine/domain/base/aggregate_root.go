package base

import "github.com/crediq/core/internal/pkg/core-engine/domain/event"

type AggregateRoot struct {
	events []event.DomainEvent
}

func (a *AggregateRoot) RaiseEvent(e event.DomainEvent) {
	a.events = append(a.events, e)
}

func (a *AggregateRoot) DrainEvents() []event.DomainEvent {
	if len(a.events) == 0 {
		return nil
	}
	events := make([]event.DomainEvent, len(a.events))
	copy(events, a.events)
	a.events = nil
	return events
}
