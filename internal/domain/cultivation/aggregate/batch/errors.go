package batch

import "errors"

var (
	ErrOwnerRequired     = errors.New("batch: owner is required")
	ErrUnitRequired      = errors.New("batch: production unit is required")
	ErrItemRequired      = errors.New("batch: cultivated item is required")
	ErrInvalidQuantity   = errors.New("batch: quantity must be >= 0")
	ErrInvalidSpacing    = errors.New("batch: spacing values must be >= 0")
	ErrInvalidTransition = errors.New("batch: invalid status transition")
	ErrAlreadyArchived   = errors.New("batch: already archived")
	ErrArchived          = errors.New("batch: archived")
)
