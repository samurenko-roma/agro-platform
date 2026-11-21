package repository

import "github.com/samurenkoroma/agro-platform/internal/shared/repository"

type WeatherProvider interface {
	repository.RepositoryProvider
	Locations() LocationRepository
	Records() RecordRepository
}
