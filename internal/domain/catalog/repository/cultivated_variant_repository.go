package repository

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_variant"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type CultivatedVariantRepository interface {
	Save(ctx context.Context, root *cultivatedvariant.CultivatedVariant) error
	GetByID(ctx context.Context, id vo.ID) (*cultivatedvariant.CultivatedVariant, error)
	GetByItem(ctx context.Context, itemID vo.ID) ([]*cultivatedvariant.CultivatedVariant, error)
	GetByType(ctx context.Context, variantType cultivatedvariant.VariantType) ([]*cultivatedvariant.CultivatedVariant, error)
	Exists(ctx context.Context, name string, itemID vo.ID) (bool, error)
	Archive(ctx context.Context, id vo.ID) error
}
