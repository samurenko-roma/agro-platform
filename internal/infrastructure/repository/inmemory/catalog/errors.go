package catalog

import "errors"

var (
	ErrAssetNotFound             = errors.New("asset: not found")
	ErrMaterialNotFound          = errors.New("material: not found")
	ErrCultivatedItemNotFound    = errors.New("cultivated item: not found")
	ErrCultivatedVariantNotFound = errors.New("cultivated variant: not found")
)
