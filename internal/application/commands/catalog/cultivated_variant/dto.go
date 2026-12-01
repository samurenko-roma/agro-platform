package cultivatedvariant

import (
	"encoding/json"

	cultivateditem "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
	cultivatedvariant "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_variant"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type CreateVariantCommand struct {
	CultivatedItemID vo.ID           `json:"cultivatedItemId" validate:"required"`
	Name             string          `json:"name" validate:"required"`
	VariantType      string          `json:"variantType" validate:"required,oneof=VARIETY BREED STRAIN"`
	VariantProfile   json.RawMessage `json:"variantProfile,omitempty" swaggertype:"object"`
	Breeder          *string         `json:"breeder,omitempty"`
}

type ArchiveCommand struct {
	ID vo.ID `json:"id" validate:"required"`
}

func isVariantTypeCompatible(kind cultivateditem.Kind, t cultivatedvariant.VariantType) bool {
	switch kind {
	case cultivateditem.KindPlant:
		return t == cultivatedvariant.VariantTypeVariety
	case cultivateditem.KindMushroom:
		return t == cultivatedvariant.VariantTypeStrain
	case cultivateditem.KindAnimal:
		return t == cultivatedvariant.VariantTypeBreed
	}
	return false
}
