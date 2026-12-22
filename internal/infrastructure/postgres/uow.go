package postgres

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samurenkoroma/agro-platform/internal/application/outbox"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type unitOfWork struct {
	pool          *pgxpool.Pool
	outboxFactory func(db uow.DB) outbox.Writer
	log           *slog.Logger // ← новое
}

func NewUnitOfWork(pool *pgxpool.Pool, outboxFactory func(db uow.DB) outbox.Writer, log *slog.Logger) uow.UnitOfWork {
	return &unitOfWork{pool: pool, outboxFactory: outboxFactory, log: log}
}

func (u *unitOfWork) Ping(ctx context.Context) error {
	return u.pool.Ping(ctx)
}

func (u *unitOfWork) Execute(
	ctx context.Context,
	build func(db uow.DB, inMemory bool) repository.RepositoryProvider,
	fn func(provider repository.RepositoryProvider, exec uow.Execution) (any, error),
) (data any, err error) {
	log := u.log

	tx, err := u.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}

	committed := false
	defer func() {
		if committed {
			return
		}
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			log.Error("uow: rollback failed",
				"rollback_error", rbErr,
				"original_error", err,
			)
		}
	}()

	exec := &execution{
		ctx:        ctx,
		aggregates: make([]aggregate.Aggregate, 0),
	}
	provider := build(tx, false)
	log.Debug("uow: transaction started", "provider", provider.ProviderName())

	defer func() {
		if r := recover(); r != nil {
			log.Error("uow: panic recovered in transaction",
				"panic", r,
				"stack", string(debug.Stack()),
			)
			err = fmt.Errorf("uow: panic in transaction: %v", r)
			data = nil
		}
	}()

	data, err = fn(provider, exec)
	if err != nil {
		log.Warn("uow: transaction rolled back", "error", err)
		return nil, err
	}

	var events []event.DomainEvent
	for _, agg := range exec.aggregates {
		events = append(events, agg.PullEvents()...)
	}
	if len(events) > 0 {
		writer := u.outboxFactory(tx)
		if err := writer.Append(ctx, events); err != nil {
			log.Error("uow: outbox append failed", "error", err)
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		log.Error("uow: commit failed", "error", err)
		return nil, err
	}
	committed = true
	log.Debug("uow: transaction committed", "events", len(events))
	return data, nil
}
