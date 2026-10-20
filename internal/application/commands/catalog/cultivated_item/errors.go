package cultivateditem

import "errors"

var (
	ErrItemAlreadyExists   = errors.New("cultivated item already exists")
	ErrInvalidKind         = errors.New("invalid cultivated item kind")
	ErrInvalidCategory     = errors.New("invalid category")
	ErrProfileKindMismatch = errors.New("growing profile kind does not match item kind")
)
