package outbox

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
)

// Publisher — доставка событий подписчикам.
// Реализации: in-memory bus (сейчас), RabbitMQ, Kafka (потом).
type Publisher interface {
	Publish(ctx context.Context, events []event.DomainEvent) error
}
