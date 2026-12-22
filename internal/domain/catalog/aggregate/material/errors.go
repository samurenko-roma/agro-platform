package material

import "errors"

var (
	ErrOwnerRequired            = errors.New("material: owner is required")
	ErrNameRequired             = errors.New("material: name is required")
	ErrInvalidType              = errors.New("material: invalid type")
	ErrProfileRequired          = errors.New("material: profile is required")
	ErrProfileTypeMismatch      = errors.New("material: profile type mismatch")
	ErrFormRequired             = errors.New("material: fertilizer form is required")
	ErrUnitRequired             = errors.New("material: unit is required")
	ErrActiveIngredientRequired = errors.New("material: active ingredient is required")
	ErrCompositionRequired      = errors.New("material: composition is required")
	ErrAmendmentTypeRequired    = errors.New("material: amendment type is required")
	ErrFeedTypeRequired         = errors.New("material: feed type is required")
	ErrPackagingTypeRequired    = errors.New("material: packaging type is required")
	ErrActiveOrganismRequired   = errors.New("material: active organism is required")
	ErrAlreadyArchived          = errors.New("material: already archived")
	ErrNotFound                 = errors.New("material: not found")
)
