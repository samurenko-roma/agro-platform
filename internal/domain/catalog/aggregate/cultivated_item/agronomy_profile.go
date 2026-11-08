package cultivateditem

// AgronomyProfile — профиль вида (растение).
//
// Временно сокращён до базовых полей (ThermalRequirements). Остальные
// (Tolerance, WaterRequirement, LightRequirement, PhenophaseGDD) вернём
// в MVP — структура JSONB в БД не меняется, это чисто код.
type AgronomyProfile struct {
	ThermalRequirements ThermalRequirements
}

func (AgronomyProfile) Kind() Kind { return KindPlant }

func (a AgronomyProfile) Validate() error {
	if a.ThermalRequirements.BaseTemperature > a.ThermalRequirements.UpperTemperature {
		return ErrInvalidThermalRange
	}
	return nil
}

type ThermalRequirements struct {
	BaseTemperature  float64
	UpperTemperature float64
}
