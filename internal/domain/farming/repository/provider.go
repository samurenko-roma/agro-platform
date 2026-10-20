package repository

import "github.com/samurenkoroma/agro-platform/internal/shared/repository"

type FarmingProvider interface {
	repository.RepositoryProvider
	CropProtocols() CropProtocolRepository
	CropStages() CropStageRepository
	Diseases() DiseaseRepository
	StressProfiles() StressRepository
}
