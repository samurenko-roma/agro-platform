package material

import "errors"

var (
	ErrMaterialNotFound = errors.New("material not found")
	ErrMaterialArchived = errors.New("material is archived")
	ErrNameRequired     = errors.New("material: name is required")
)
