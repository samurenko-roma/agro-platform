package cultivatedvariant

import "errors"

var (
	ErrProfileTypeMismatch         = errors.New("variant profile type does not match variant type")
	ErrInvalidMaturity             = errors.New("maturity days must be >= 0")
	ErrInvalidTemperatureTolerance = errors.New("temperature min must be <= max")
	ErrInvalidHumidityTolerance    = errors.New("humidity min must be <= max")
	ErrInvalidHeightRange          = errors.New("height min must be <= max")
	ErrInvalidHarvestMode          = errors.New("invalid harvest mode")
	ErrInvalidHarvestCount         = errors.New("harvest count must be >= 0")
	ErrInvalidHarvestWindow        = errors.New("harvest window must be >= 0")
	ErrInvalidAverageWeight        = errors.New("average weight must be >= 0")
	ErrInvalidMilkYield            = errors.New("milk yield must be >= 0")
	ErrInvalidMaturityAge          = errors.New("maturity age must be >= 0")
	ErrInvalidYield                = errors.New("yield must be >= 0")
	ErrInvalidCycleDays            = errors.New("cycle days must be > 0")
	ErrInvalidFruitingTemperature  = errors.New("fruiting temperature min must be <= max")
	ErrProfileRequired             = errors.New("growing profile is required for this operation")
	ErrAlreadyArchived             = errors.New("cultivated variant already archived")
	ErrInvalidVariantType          = errors.New("invalid variant type")
	ErrIncompatibleVariant         = errors.New("variant type is not compatible with item kind")
)
