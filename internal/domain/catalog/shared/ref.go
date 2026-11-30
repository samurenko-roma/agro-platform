package shared

import vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"

type CatalogType string

const (
	TypeCultivatedItem    CatalogType = "CULTIVATED_ITEM"
	TypeCultivatedVariant CatalogType = "CULTIVATED_VARIANT"
	TypeMaterial          CatalogType = "MATERIAL"
	TypeAsset             CatalogType = "ASSET"
	TypeService           CatalogType = "SERVICE"
)

func (t CatalogType) IsValid() bool {
	switch t {
	case TypeCultivatedItem, TypeCultivatedVariant, TypeMaterial, TypeAsset, TypeService:
		return true
	}
	return false
}

type CatalogRef struct {
	Type CatalogType `json:"type"`
	ID   vo.ID       `json:"id"`
}

func (r CatalogRef) Validate() error {
	if !r.Type.IsValid() {
		return ErrInvalidCatalogType
	}
	if r.ID.IsZero() {
		return ErrCatalogIDRequired
	}
	return nil
}
