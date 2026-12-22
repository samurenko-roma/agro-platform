package outbox

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
)

type DirectWriter struct {
	pub Publisher
}

func NewDirectWriter(pub Publisher) Writer { return &DirectWriter{pub: pub} }

func (w *DirectWriter) Append(ctx context.Context, events []event.DomainEvent) error {
	if len(events) == 0 {
		return nil
	}
	return w.pub.Publish(ctx, events)
}
