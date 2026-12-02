package testutil

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/outbox"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type fakeExecution struct {
	aggregates []aggregate.Aggregate
}

func (e *fakeExecution) RegisterAggregate(agg aggregate.Aggregate) {
	e.aggregates = append(e.aggregates, agg)
}

type FakeUoW struct {
	Provider repository.RepositoryProvider
	Outbox   outbox.Writer
}

func (f *FakeUoW) Execute(
	ctx context.Context,
	_ func(db uow.DB) repository.RepositoryProvider,
	fn func(provider repository.RepositoryProvider, exec uow.Execution) (any, error),
) (any, error) {
	exec := &fakeExecution{}
	data, err := fn(f.Provider, exec)
	if err != nil {
		return nil, err
	}
	var events []event.DomainEvent
	for _, agg := range exec.aggregates {
		events = append(events, agg.PullEvents()...)
	}
	if len(events) > 0 && f.Outbox != nil {
		if err := f.Outbox.Append(ctx, events); err != nil {
			return nil, err
		}
	}
	return data, nil
}

func (f *FakeUoW) Ping(ctx context.Context) error { return nil }

var _ uow.UnitOfWork = (*FakeUoW)(nil)
