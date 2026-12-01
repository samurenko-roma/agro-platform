package cultivatedvariant

import "errors"

var (
	ErrVariantAlreadyExists = errors.New("cultivated variant already exists")
	ErrProfileTypeMismatch  = errors.New("variant profile type does not match variant type")
	ErrIncompatibleVariant  = errors.New("variant type is not compatible with item kind")
)
