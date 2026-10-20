package catalog

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_variant"
	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type cultivatedVariantRepository struct {
	items map[vo.ID]*cultivatedvariant.CultivatedVariant
}

func NewCultivatedVariantRepository() repository.CultivatedVariantRepository {
	return &cultivatedVariantRepository{items: make(map[vo.ID]*cultivatedvariant.CultivatedVariant)}
}

func (c cultivatedVariantRepository) Save(ctx context.Context, root *cultivatedvariant.CultivatedVariant) error {
	//TODO implement me
	panic("implement me")
}

func (c cultivatedVariantRepository) GetByID(ctx context.Context, id vo.ID) (*cultivatedvariant.CultivatedVariant, error) {
	//TODO implement me
	panic("implement me")
}

func (c cultivatedVariantRepository) GetByItem(ctx context.Context, itemID vo.ID) ([]*cultivatedvariant.CultivatedVariant, error) {
	//TODO implement me
	panic("implement me")
}

func (c cultivatedVariantRepository) GetByType(ctx context.Context, variantType cultivatedvariant.VariantType) ([]*cultivatedvariant.CultivatedVariant, error) {
	//TODO implement me
	panic("implement me")
}

func (c cultivatedVariantRepository) Exists(ctx context.Context, name string, itemID vo.ID) (bool, error) {
	//TODO implement me
	panic("implement me")
}

func (c cultivatedVariantRepository) Archive(ctx context.Context, id vo.ID) error {
	//TODO implement me
	panic("implement me")
}
