package shared

import "errors"

var (
	ErrInvalidCatalogType = errors.New("catalog: invalid type")
	ErrCatalogIDRequired  = errors.New("catalog: id is required")
)
