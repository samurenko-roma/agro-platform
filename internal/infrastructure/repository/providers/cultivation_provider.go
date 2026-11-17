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
	plantings    domain.PlantingRepository
}

func NewCultivationProvider(db uow.DB) repository.RepositoryProvider {
	return &cultivationProvider{db: db}
}

func (p *cultivationProvider) ProviderName() string { return "cultivation" }

func (p *cultivationProvider) GrowingPlans() domain.GrowingPlanRepository {
	if p.growingPlans == nil {
		p.growingPlans = postgres.NewGrowingPlanRepository(p.db)
	}
	return p.growingPlans
}

func (p *cultivationProvider) Plantings() domain.PlantingRepository {
	if p.plantings == nil {
		p.plantings = postgres.NewPlantingRepository(p.db)
	}
	return p.plantings
}

var _ domain.CultivationProvider = (*cultivationProvider)(nil)
