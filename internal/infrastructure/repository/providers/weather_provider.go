package providers

import (
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/weather/repository"
	inmemory "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/inmemory/weather"
	postgres "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/postgres/weather"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type weatherProvider struct {
	db        uow.DB
	inMemory  bool
	locations domain.LocationRepository
	records   domain.RecordRepository
}

func NewWeatherProvider(db uow.DB, inMemory bool) repository.RepositoryProvider {
	return &weatherProvider{db: db, inMemory: inMemory}
}

func (p *weatherProvider) ProviderName() string { return "weather" }

func (p *weatherProvider) Locations() domain.LocationRepository {
	if p.locations == nil {
		if p.inMemory {
			p.locations = inmemory.NewLocationRepository()
		} else {
			p.locations = postgres.NewLocationRepository(p.db)
		}
	}
	return p.locations
}

func (p *weatherProvider) Records() domain.RecordRepository {
	if p.records == nil {
		if p.inMemory {
			p.records = inmemory.NewRecordRepository()
		} else {
			p.records = postgres.NewRecordRepository(p.db)
		}
	}
	return p.records
}

var _ domain.WeatherProvider = (*weatherProvider)(nil)
