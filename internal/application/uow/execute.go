package uow

import (
	"context"
	"fmt"

	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

func ExecuteAs[P repository.RepositoryProvider, R any](
	ctx context.Context,
	u UnitOfWork,
	build func(db DB, inMemory bool) repository.RepositoryProvider,
	fn func(p P, exec Execution) (R, error),
) (R, error) {
	var zero R
	res, err := u.Execute(ctx, build, func(provider repository.RepositoryProvider, exec Execution) (any, error) {
		p, ok := provider.(P)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}
		return fn(p, exec)
	})
	if err != nil {
		return zero, err
	}
	r, ok := res.(R)
	if !ok {
		return zero, fmt.Errorf("uow: unexpected result type %T", res)
	}
	return r, nil
}
