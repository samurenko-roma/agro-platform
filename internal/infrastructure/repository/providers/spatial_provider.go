package providers

import (
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/spatial/repository"
	inmemory "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/inmemory/spatial"
	postgres "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/postgres/spatial"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type spatialProvider struct {
	db        uow.DB
	inMemory  bool
	units     domain.ProductionUnitRepository
	snapshots domain.LayoutSnapshotRepository
}

func (p *spatialProvider) ProviderName() string {
	return "spatial"
}

func NewSpatialProvider(db uow.DB, inMemory bool) repository.RepositoryProvider {
	return &spatialProvider{db: db, inMemory: inMemory}
}

func (p *spatialProvider) Units() domain.ProductionUnitRepository {
	if p.units != nil {
		return p.units
	}
	if p.inMemory {
		p.units = inmemory.NewProductionUnitRepository()
	} else {
		p.units = postgres.NewProductionUnits(p.db)
	}
	return p.units
}

func (p *spatialProvider) Snapshots() domain.LayoutSnapshotRepository {
	if p.snapshots != nil {
		return p.snapshots
	}
	if p.inMemory {
		p.snapshots = inmemory.NewLayoutSnapshotRepository()
	} else {
		p.snapshots = postgres.NewSnapshotRepository(p.db)
	}
	return p.snapshots
}

var _ domain.SpatialProvider = (*spatialProvider)(nil)
