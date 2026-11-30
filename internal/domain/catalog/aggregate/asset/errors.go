package asset

import "errors"

var (
	ErrOwnerRequired          = errors.New("asset: owner is required")
	ErrNameRequired           = errors.New("asset: name is required")
	ErrInvalidType            = errors.New("asset: invalid type")
	ErrProfileRequired        = errors.New("asset: profile is required")
	ErrProfileTypeMismatch    = errors.New("asset: profile type mismatch")
	ErrToolTypeRequired       = errors.New("asset: tool type is required")
	ErrPartNumberRequired     = errors.New("asset: part number is required")
	ErrEquipmentTypeRequired  = errors.New("asset: equipment type is required")
	ErrConsumableTypeRequired = errors.New("asset: consumable type is required")
	ErrMachineryTypeRequired  = errors.New("asset: machinery type is required")
	ErrAlreadyArchived        = errors.New("asset: already archived")
)
