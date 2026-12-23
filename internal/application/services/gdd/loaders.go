package gdd

import (
	"context"
	"fmt"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	item "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
	variant "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_variant"
	catalog "github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	"github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	cultivation "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	productionunit "github.com/samurenkoroma/agro-platform/internal/domain/spatial/aggregate/production_unit"
	"github.com/samurenkoroma/agro-platform/internal/domain/spatial/repository"
	"github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/location"
	"github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/record"
	weather "github.com/samurenkoroma/agro-platform/internal/domain/weather/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	sharedrepo "github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

func (s *Service) loadProductionUnit(ctx context.Context, productionUnitId, ownerID vo.ID) (*productionunit.ProductionUnit, error) {
	var pu *productionunit.ProductionUnit
	_, err := s.uow.Execute(ctx, providers.NewSpatialProvider, func(p sharedrepo.RepositoryProvider, _ uow.Execution) (any, error) {
		sp, ok := p.(repository.SpatialProvider)
		if !ok {
			return nil, fmt.Errorf("expected SpatialProvider")
		}
		var err error
		pu, err = sp.Units().GetByID(ctx, productionUnitId, ownerID)
		return nil, err
	})
	return pu, err
}

func (s *Service) loadLocation(ctx context.Context, locationId vo.ID) (*location.Location, error) {
	var loc *location.Location
	_, err := s.uow.Execute(ctx, providers.NewWeatherProvider, func(p sharedrepo.RepositoryProvider, _ uow.Execution) (any, error) {
		w, ok := p.(weather.WeatherProvider)
		if !ok {
			return nil, fmt.Errorf("expected SpatialProvider")
		}
		var err error
		loc, err = w.Locations().GetByID(ctx, locationId)
		return nil, err
	})
	return loc, err
}

func (s *Service) loadHistory(ctx context.Context, locationId vo.ID, from, to time.Time) ([]*record.Record, error) {
	var records []*record.Record
	_, err := s.uow.Execute(ctx, providers.NewWeatherProvider, func(p sharedrepo.RepositoryProvider, _ uow.Execution) (any, error) {
		wp, ok := p.(weather.WeatherProvider)
		if !ok {
			return nil, fmt.Errorf("expected SpatialProvider")
		}
		var err error
		records, err = wp.Records().ListHistorical(ctx, weather.RecordFilter{
			LocationID: &locationId,
			From:       &from,
			To:         &to,
		})
		return nil, err
	})
	return records, err
}

func (s *Service) loadBatch(ctx context.Context, id, ownerID vo.ID) (*batch.Batch, error) {
	var b *batch.Batch
	_, err := s.uow.Execute(ctx, providers.NewCultivationProvider, func(p sharedrepo.RepositoryProvider, _ uow.Execution) (any, error) {
		cp, ok := p.(cultivation.CultivationProvider)
		if !ok {
			return nil, fmt.Errorf("expected CultivationProvider")
		}
		var err error
		b, err = cp.Batches().GetByID(ctx, id, ownerID)
		return nil, err
	})
	return b, err
}

func (s *Service) loadItem(ctx context.Context, id vo.ID) (*item.CultivatedItem, error) {
	var it *item.CultivatedItem
	_, err := s.uow.Execute(ctx, providers.NewCatalogProvider, func(p sharedrepo.RepositoryProvider, _ uow.Execution) (any, error) {
		cp, ok := p.(catalog.CatalogProvider)
		if !ok {
			return nil, fmt.Errorf("expected CatalogProvider")
		}
		var err error
		it, err = cp.CultivatedItems().GetByID(ctx, id)
		return nil, err
	})
	return it, err
}

func (s *Service) loadVariant(ctx context.Context, id vo.ID) (*variant.CultivatedVariant, error) {
	var v *variant.CultivatedVariant
	_, err := s.uow.Execute(ctx, providers.NewCatalogProvider, func(p sharedrepo.RepositoryProvider, _ uow.Execution) (any, error) {
		cp, ok := p.(catalog.CatalogProvider)
		if !ok {
			return nil, fmt.Errorf("expected CatalogProvider")
		}
		var err error
		v, err = cp.CultivatedVariants().GetByID(ctx, id)
		return nil, err
	})
	return v, err
}

func (s *Service) load(ctx context.Context, batchID, ownerID vo.ID) (*batch.Batch, *location.Location, *item.CultivatedItem, error) {
	b, err := s.loadBatch(ctx, batchID, ownerID)
	if err != nil {
		return nil, nil, nil, err
	}

	pu, err := s.loadProductionUnit(ctx, b.ProductionUnitID, ownerID)
	if err != nil {
		return nil, nil, nil, err
	}
	if pu.LocationID == nil {
		return nil, nil, nil, productionunit.ErrInvalidLocation
	}

	loc, err := s.loadLocation(ctx, *pu.LocationID)
	if err != nil {
		return nil, nil, nil, err
	}

	it, err := s.loadItem(ctx, b.CultivatedItemID)
	if err != nil {
		return nil, nil, nil, err
	}

	return b, loc, it, nil
}
