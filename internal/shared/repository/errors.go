package repository

import "errors"

var (
	ErrInvalidProviderType = errors.New("invalid provider type")
	ErrOwnerMismatch       = errors.New("cultivation: owner_id mismatch on save")
)
