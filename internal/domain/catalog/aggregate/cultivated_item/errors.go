package cultivateditem

import "errors"

var (
	ErrProfileKindMismatch          = errors.New("growing profile kind does not match item kind")
	ErrInvalidThermalRange          = errors.New("base temperature must be <= upper temperature")
	ErrInvalidTemperatureTolerance  = errors.New("temperature min must be <= max")
	ErrInvalidHumidityTolerance     = errors.New("humidity min must be <= max")
	ErrInvalidWaterRange            = errors.New("water daily need min must be <= opt")
	ErrInvalidPPFDRange             = errors.New("ppfd min must be <= opt")
	ErrInvalidDayLengthRange        = errors.New("day length min must be <= opt")
	ErrInvalidMaturity              = errors.New("maturity days must be >= 0")
	ErrInvalidCycleDays             = errors.New("cycle days must be > 0")
	ErrInvalidFruitingWaves         = errors.New("fruiting waves must be >= 0")
	ErrInvalidFruitingTemperature   = errors.New("fruiting temperature min must be <= max")
	ErrInvalidIncubationTemperature = errors.New("incubation temperature min must be <= max")
	ErrInvalidHumidity              = errors.New("humidity min must be <= max")
	ErrInvalidFeedingPerDay         = errors.New("feeding per day must be >= 0")
	ErrInvalidWaterPerDay           = errors.New("water per day must be >= 0")
	ErrInvalidAverageWeight         = errors.New("average weight must be >= 0")
	ErrInvalidMaturityAge           = errors.New("maturity age days must be >= 0")
	ErrInvalidSpacePerHead          = errors.New("space per head must be >= 0")
	ErrInvalidProductivity          = errors.New("productivity amount must be >= 0")
	ErrInvalidKind                  = errors.New("invalid item kind")
	ErrInvalidCategory              = errors.New("invalid category")
	ErrProfileRequired              = errors.New("growing profile is required for this operation")
	ErrAlreadyArchived              = errors.New("cultivated item already archived")
)
