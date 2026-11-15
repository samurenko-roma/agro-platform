package cultivatedvariant

import vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"

// VarietyProfile — профиль сорта (растение).
//
// Временно сокращён до Maturity/Spacing/Yield/Tolerance.
// Growth и Harvest вернём в MVP (структура JSONB не меняется).
type VarietyProfile struct {
	Maturity  *vo.Maturity          `json:"Maturity,omitempty"`
	Tolerance *EnvironmentTolerance `json:"Tolerance,omitempty"`
}

func (VarietyProfile) Type() VariantType { return VariantTypeVariety }

func (v VarietyProfile) Validate() error {
	if v.Maturity != nil && v.Maturity.DaysToHarvest != nil && *v.Maturity.DaysToHarvest < 0 {
		return ErrInvalidMaturity
	}
	if v.Tolerance != nil {
		if v.Tolerance.Temperature != nil && v.Tolerance.Temperature.IsInvalid() {
			return ErrInvalidTemperatureTolerance
		}
		if v.Tolerance.Humidity != nil && v.Tolerance.Humidity.IsInvalid() {
			return ErrInvalidHumidityTolerance
		}
	}
	return nil
}
