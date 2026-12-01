package postgres

import (
	"context"
	"fmt"
	"runtime/debug"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	"github.com/samurenkoroma/agro-platform/internal/shared/bus"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
	"github.com/samurenkoroma/agro-platform/pkg/logger"
)

type unitOfWork struct {
	pool *pgxpool.Pool
	bus  bus.EventBus
}

func NewUnitOfWork(pool *pgxpool.Pool, bus bus.EventBus) uow.UnitOfWork {
	return &unitOfWork{
		pool: pool,
		bus:  bus,
	}
}

func (u *unitOfWork) Ping(ctx context.Context) error {
	return u.pool.Ping(ctx)
}

func (u *unitOfWork) Execute(
	ctx context.Context,
	build func(db uow.DB) repository.RepositoryProvider,
	fn func(provider repository.RepositoryProvider, exec uow.Execution) (any, error),
) (data any, err error) {
	log := logger.FromContext(ctx)

	tx, err := u.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}

	committed := false
	defer func() {
		if committed {
			return
		}
		// rollback при ошибке ИЛИ панике
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			log.Error("uow: rollback failed",
				"rollback_error", rbErr,
				"original_error", err,
				"panic", recover() != nil, // не трогаем recover здесь, только флаг
			)
		}
	}()

	exec := &execution{
		ctx:        ctx,
		aggregates: make([]aggregate.Aggregate, 0),
	}
	provider := build(tx)
	log.Debug("uow: transaction started", "provider", provider.ProviderName())

	// recover: паника → rollback (через defer) → вернуть ошибку, не ронять процесс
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

	if err := tx.Commit(ctx); err != nil {
		log.Error("uow: commit failed", "error", err)
		return nil, err
	}
	committed = true
	log.Debug("uow: transaction committed")

	if err := u.dispatchEvents(ctx, exec); err != nil {
		log.Error("uow: event dispatch failed (data already committed)", "error", err)
	}
	log.Debug("uow: events dispatched")
	return data, nil
}

func (u *unitOfWork) dispatchEvents(ctx context.Context, exec *execution) error {
	log := logger.FromContext(ctx)
	for {

		var events []event.DomainEvent

		for _, agg := range exec.aggregates {
			events = append(events, agg.PullEvents()...)
		}

		exec.aggregates = nil

		if len(events) == 0 {
			return nil
		}
		log.Debug("uow: dispatching events", "count", len(events))

		for _, e := range events {
			log.Debug("uow: event dispatched",
				"event_type", e.EventType(),
				"aggregate_id", e.AggregateID(),
			)
		}

		if err := u.bus.Publish(ctx, events); err != nil {
			return err
		}
	}
}
