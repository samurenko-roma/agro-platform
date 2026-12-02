package outbox

import (
	"context"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
)

type Message struct {
	ID          string
	EventType   string
	AggregateID string
	Payload     []byte
	OccurredAt  time.Time
	Attempts    int
	NextRetryAt time.Time
}

// Writer — Append в транзакции (uow).
type Writer interface {
	Append(ctx context.Context, events []event.DomainEvent) error
}

// Reader — relay.
type Reader interface {
	FetchPending(ctx context.Context, limit int) ([]Message, error)
	MarkProcessed(ctx context.Context, id string) error
	MarkFailed(ctx context.Context, id string, cause error) error
}
