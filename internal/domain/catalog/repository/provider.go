package repository

import "github.com/samurenkoroma/agro-platform/internal/shared/repository"

type CatalogProvider interface {
	repository.RepositoryProvider
	CultivatedItems() CultivatedItemRepository
	CultivatedVariants() CultivatedVariantRepository
	Materials() MaterialRepository
	Assets() AssetRepository
}
