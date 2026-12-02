package testutil

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
)

type NoopOutbox struct{}

func (NoopOutbox) Append(ctx context.Context, events []event.DomainEvent) error { return nil }
