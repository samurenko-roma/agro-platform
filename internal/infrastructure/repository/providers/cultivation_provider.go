package providers

import (
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	inmemory "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/inmemory/cultivation"
	postgres "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/postgres/cultivation"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type cultivationProvider struct {
	db           uow.DB
	inMemory     bool
	growingPlans domain.GrowingPlanRepository
	batches      domain.BatchRepository
}

func NewCultivationProvider(db uow.DB, inMemory bool) repository.RepositoryProvider {
	return &cultivationProvider{db: db, inMemory: inMemory}
}

func (p *cultivationProvider) ProviderName() string { return "cultivation" }

func (p *cultivationProvider) GrowingPlans() domain.GrowingPlanRepository {
	if p.growingPlans == nil {
		if p.inMemory {
			p.growingPlans = inmemory.NewGrowingPlanRepository()
		} else {
			p.growingPlans = postgres.NewGrowingPlanRepository(p.db)
		}
	}
	return p.growingPlans
}

func (p *cultivationProvider) Batches() domain.BatchRepository {
	if p.batches == nil {
		if p.inMemory {
			p.batches = inmemory.NewBatchRepository()
		} else {
			p.batches = postgres.NewBatchRepository(p.db)
		}
	}
	return p.batches
}

var _ domain.CultivationProvider = (*cultivationProvider)(nil)
