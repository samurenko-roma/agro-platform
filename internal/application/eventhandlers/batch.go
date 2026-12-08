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
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

// SpatialHandlers — handler'ы для событий batch.
// Возвращает map «event_type → []Handler» (event.Handlers).
func SpatialHandlers(u uow.UnitOfWork) event.Handlers {
	return event.Handlers{
		batch.EventPlanned:    {onPlanned(u)},
		batch.EventStarted:    {onActive(u)},
		batch.EventFruiting:   {onActive(u)},
		batch.EventHarvesting: {onActive(u)},
		batch.EventCompleted:  {onRelease(u)},
		batch.EventFailed:     {onRelease(u)},
	}
}

// --- handlers ---

func onPlanned(u uow.UnitOfWork) event.Handler {
	return func(ctx context.Context, e event.DomainEvent) error {
		evt, ok := e.(*batch.Planned)
		if !ok {
			return fmt.Errorf("unexpected event type: %T", e)
		}
		return setUnitStatus(ctx, u, evt.ProductionUnitID, evt.OwnerId, unitStatusPreparation)
	}
}

func onActive(u uow.UnitOfWork) event.Handler {
	return func(ctx context.Context, e event.DomainEvent) error {
		var unitID, ownerId vo.ID
		switch evt := e.(type) {
		case *batch.Started:
			unitID = evt.ProductionUnitID
			ownerId = evt.OwnerId
		case *batch.Fruiting:
			unitID = evt.ProductionUnitID
			ownerId = evt.OwnerId
		case *batch.Harvesting:
			unitID = evt.ProductionUnitID
			ownerId = evt.OwnerId
		default:
			return fmt.Errorf("unexpected event type: %T", e)
		}
		return setUnitStatus(ctx, u, unitID, ownerId, unitStatusGrowing)
	}
}

func onRelease(u uow.UnitOfWork) event.Handler {
	return func(ctx context.Context, e event.DomainEvent) error {
		var unitID, ownerId vo.ID
		switch evt := e.(type) {
		case *batch.Completed:
			unitID = evt.ProductionUnitID
			ownerId = evt.OwnerId
		case *batch.Failed:
			unitID = evt.ProductionUnitID
			ownerId = evt.OwnerId
		default:
			return fmt.Errorf("unexpected event type: %T", e)
		}
		return setUnitStatus(ctx, u, unitID, ownerId, unitStatusEmpty)
	}
}

// --- helpers ---

const (
	unitStatusPreparation = "preparation"
	unitStatusGrowing     = "growing"
	unitStatusEmpty       = "empty"
)

func setUnitStatus(ctx context.Context, u uow.UnitOfWork, unitID vo.ID, ownerID vo.ID, status string) error {

	_, err := u.Execute(ctx, spatialProviders.NewSpatialProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		sp, ok := provider.(spatialrepo.SpatialProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}
		unit, err := sp.Units().GetByID(ctx, unitID, ownerID)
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
