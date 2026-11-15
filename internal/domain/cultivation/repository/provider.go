package repository

import "github.com/samurenkoroma/agro-platform/internal/shared/repository"

type CultivationProvider interface {
	repository.RepositoryProvider
	GrowingPlans() GrowingPlanRepository
	// Plantings() PlantingRepository — потом
}
