package inmemory

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/outbox"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
)

type Publisher struct{ bus *InMemoryEventBus }

func NewPublisher(bus *InMemoryEventBus) outbox.Publisher {
	return &Publisher{bus: bus}
}

func (p *Publisher) Publish(ctx context.Context, events []event.DomainEvent) error {
	return p.bus.Publish(ctx, events)
}
