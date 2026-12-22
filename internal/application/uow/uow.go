package uow

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type UnitOfWork interface {
	Execute(
		ctx context.Context,
		build func(DB, bool) repository.RepositoryProvider,
		fn func(provider repository.RepositoryProvider, exec Execution) (any, error),
	) (any, error)
	Ping(ctx context.Context) error
}

type Execution interface {
	RegisterAggregate(aggregate.Aggregate)
}
