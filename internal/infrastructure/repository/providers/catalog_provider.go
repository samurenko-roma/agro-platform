package providers

import (
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	inmemory "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/inmemory/catalog"
	postgres "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/postgres/catalog"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type catalogProvider struct {
	db                uow.DB
	inMemory          bool
	cultivatedItem    domain.CultivatedItemRepository
	cultivatedVariant domain.CultivatedVariantRepository
	material          domain.MaterialRepository
	asset             domain.AssetRepository
}

func (p *catalogProvider) Materials() domain.MaterialRepository {
	if p.material != nil {
		return p.material
	}
	if p.inMemory {
		p.material = inmemory.NewMaterialRepository()
	} else {
		p.material = postgres.NewMaterialRepository(p.db)
	}
	return p.material
}

func (p *catalogProvider) Assets() domain.AssetRepository {
	if p.asset != nil {
		return p.asset
	}
	if p.inMemory {
		p.asset = inmemory.NewAssetRepository()
	} else {
		p.asset = postgres.NewAssetRepository(p.db)
	}
	return p.asset
}

func (p *catalogProvider) ProviderName() string {
	return "catalog"
}

func NewCatalogProvider(db uow.DB, inMemory bool) repository.RepositoryProvider {
	return &catalogProvider{db: db, inMemory: inMemory}
}

func (p *catalogProvider) CultivatedItems() domain.CultivatedItemRepository {
	if p.cultivatedItem != nil {
		return p.cultivatedItem
	}
	if p.inMemory {
		p.cultivatedItem = inmemory.NewCultivatedItemRepository()
	} else {
		p.cultivatedItem = postgres.NewCultivatedItemRepository(p.db)
	}
	return p.cultivatedItem
}

func (p *catalogProvider) CultivatedVariants() domain.CultivatedVariantRepository {
	if p.cultivatedVariant != nil {
		return p.cultivatedVariant
	}
	if p.inMemory {
		p.cultivatedVariant = inmemory.NewCultivatedVariantRepository()
	} else {
		p.cultivatedVariant = postgres.NewCultivatedVariantRepository(p.db)
	}
	return p.cultivatedVariant
}

var _ domain.CatalogProvider = (*catalogProvider)(nil)
