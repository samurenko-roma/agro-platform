package eventhandlers

import (
	"context"
	"errors"
	"fmt"

	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	productionunit "github.com/samurenkoroma/agro-platform/internal/domain/spatial/aggregate/production_unit"
	spatialrepo "github.com/samurenkoroma/agro-platform/internal/domain/spatial/repository"
	spatialProviders "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/shared/bus"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

func RegisterBatchHandlers(eventBus bus.EventBus, uow uow.UnitOfWork) {
	eventBus.Register(batch.EventPlanned, onPlanned(uow))
	eventBus.Register(batch.EventStarted, onActive(uow))
	eventBus.Register(batch.EventFruiting, onActive(uow))
	eventBus.Register(batch.EventHarvesting, onActive(uow))
	eventBus.Register(batch.EventCompleted, onRelease(uow))
	eventBus.Register(batch.EventFailed, onRelease(uow))
}

// --- handlers ---

func onPlanned(u uow.UnitOfWork) bus.EventHandler {
	return func(ctx context.Context, e event.DomainEvent) error {
		evt, ok := e.(batch.Planned)
		if !ok {
			return fmt.Errorf("unexpected event type: %T", e)
		}
		return setUnitStatus(ctx, u, evt.ProductionUnitID, unitStatusPreparation)
	}
}

func onActive(u uow.UnitOfWork) bus.EventHandler {
	return func(ctx context.Context, e event.DomainEvent) error {
		var unitID vo.ID
		switch evt := e.(type) {
		case batch.Started:
			unitID = evt.ProductionUnitID
		case batch.Fruiting:
			unitID = evt.ProductionUnitID
		case batch.Harvesting:
			unitID = evt.ProductionUnitID
		default:
			return fmt.Errorf("unexpected event type: %T", e)
		}
		return setUnitStatus(ctx, u, unitID, unitStatusGrowing)
	}
}

func onRelease(u uow.UnitOfWork) bus.EventHandler {
	return func(ctx context.Context, e event.DomainEvent) error {
		var unitID vo.ID
		switch evt := e.(type) {
		case batch.Completed:
			unitID = evt.ProductionUnitID
		case batch.Failed:
			unitID = evt.ProductionUnitID
		default:
			return fmt.Errorf("unexpected event type: %T", e)
		}
		return setUnitStatus(ctx, u, unitID, unitStatusEmpty)
	}
}

// --- helpers ---

const (
	unitStatusPreparation = "preparation"
	unitStatusGrowing     = "growing"
	unitStatusEmpty       = "empty"
)

// setUnitStatus загружает ProductionUnit и переводит в нужный статус.
// Occupy/Release/SetPreparation идемпотентны (no-op, если уже в статусе).
// Если unit уже архивирован — ошибка (ErrAlreadyArchived) пробрасывается,
// но мы её игнорируем: статус batch всё равно уже сохранён, а архивный
// unit менять нельзя.
func setUnitStatus(ctx context.Context, u uow.UnitOfWork, unitID vo.ID, status string) error {
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return err
	}

	_, err = u.Execute(ctx, spatialProviders.NewSpatialProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		sp, ok := provider.(spatialrepo.SpatialProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}
		unit, err := sp.Units().GetByID(ctx, unitID, orgID)
		if err != nil {
			return nil, fmt.Errorf("production unit %s: %w", unitID, err)
		}
		if unit == nil {
			return nil, fmt.Errorf("production unit %s not found", unitID)
		}

		switch status {
		case unitStatusPreparation:
			if err := unit.SetPreparation(); err != nil && !errors.Is(err, productionunit.ErrAlreadyArchived) {
				return nil, err
			}
		case unitStatusGrowing:
			if err := unit.Occupy(); err != nil && !errors.Is(err, productionunit.ErrAlreadyArchived) {
				return nil, err
			}
		case unitStatusEmpty:
			if err := unit.Release(); err != nil && !errors.Is(err, productionunit.ErrAlreadyArchived) {
				return nil, err
			}
		}

		if err := sp.Units().Save(ctx, unit); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(unit)
		return nil, nil
	})
	return err
}
