package stockitem

import "errors"

var (
	ErrOwnerRequired        = errors.New("stock item: owner is required")
	ErrNameRequired         = errors.New("stock item: name is required")
	ErrInvalidCategory      = errors.New("stock item: invalid category")
	ErrInvalidKind          = errors.New("stock item: invalid kind")
	ErrInvalidUnit          = errors.New("stock item: invalid unit")
	ErrInvalidQuantity      = errors.New("stock item: quantity must be > 0")
	ErrInsufficientQuantity = errors.New("stock item: insufficient quantity")
	ErrAlreadyArchived      = errors.New("stock item: already archived")
)
