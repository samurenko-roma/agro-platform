package cultivatedvariant

import "errors"

var (
	ErrVariantAlreadyExists = errors.New("cultivated variant already exists")
	ErrInvalidVariantType   = errors.New("invalid variant type")
	ErrProfileTypeMismatch  = errors.New("variant profile type does not match variant type")
	ErrIncompatibleVariant  = errors.New("variant type is not compatible with item kind")
)
