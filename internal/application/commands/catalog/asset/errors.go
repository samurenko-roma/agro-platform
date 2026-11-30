package asset

import "errors"

var (
	ErrAssetNotFound = errors.New("asset not found")
	ErrAssetArchived = errors.New("asset is archived")
	ErrNameRequired  = errors.New("asset: name is required")
)
