package providers

import (
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	postgres "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/postgres/cultivation"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type cultivationProvider struct {
	db           uow.DB
	growingPlans domain.GrowingPlanRepository
	batches      domain.BatchRepository
	inMemory     bool
}

func NewCultivationProvider(db uow.DB, inMemory bool) repository.RepositoryProvider {
	return &cultivationProvider{db: db, inMemory: inMemory}
}

func (p *cultivationProvider) ProviderName() string { return "cultivation" }

func (p *cultivationProvider) GrowingPlans() domain.GrowingPlanRepository {
	if p.growingPlans == nil {
		p.growingPlans = postgres.NewGrowingPlanRepository(p.db)
	}
	return p.growingPlans
}

func (p *cultivationProvider) Batches() domain.BatchRepository {
	if p.batches == nil {
		p.batches = postgres.NewBatchRepository(p.db)
	}
	return p.batches
}

var _ domain.CultivationProvider = (*cultivationProvider)(nil)
