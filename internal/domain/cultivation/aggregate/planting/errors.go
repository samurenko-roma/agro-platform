package planting

import "errors"

var (
	ErrOwnerRequired     = errors.New("planting: owner is required")
	ErrUnitRequired      = errors.New("planting: production unit is required")
	ErrItemRequired      = errors.New("planting: cultivated item is required")
	ErrInvalidQuantity   = errors.New("planting: quantity must be >= 0")
	ErrInvalidSpacing    = errors.New("planting: spacing values must be >= 0")
	ErrInvalidTransition = errors.New("planting: invalid status transition")
	ErrAlreadyArchived   = errors.New("planting: already archived")
	ErrArchived          = errors.New("planting: archived")
)
