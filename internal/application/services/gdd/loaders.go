package gdd

import (
	"context"
	"fmt"

	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	item "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
	variant "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_variant"
	catalog "github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	batch "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	cultivation "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	sharedrepo "github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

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

func (s *Service) coords(ctx context.Context, unitID, ownerID vo.ID) (lat, lon float64, err error) {
	// TODO: загрузить ProductionUnit.location / Organization.location.
	// Пока — заглушка: нужен доступ к spatial (location) и iam (organization).
	return 0, 0, fmt.Errorf("coords: not implemented yet (ProductionUnit.location / Organization.location)")
}
