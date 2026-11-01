package cultivatedvariant

import vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"

type VarietyProfile struct {
	Maturity    vo.Maturity
	Spacing     PlantSpacing
	Growth      GrowthProfile
	Yield       YieldPotential
	Environment EnvironmentTolerance
	Harvest     HarvestProfile
}

func (VarietyProfile) Type() VariantType { return VariantTypeVariety }

func (v VarietyProfile) Validate() error {
	if v.Maturity.DaysToHarvest != nil && *v.Maturity.DaysToHarvest < 0 {
		return ErrInvalidMaturity
	}
	if v.Environment.Temperature != nil {
		if !v.Environment.Temperature.IsValid() {
			return ErrInvalidTemperatureTolerance
		}
	}
	if v.Environment.Humidity != nil {
		if !v.Environment.Humidity.IsValid() {
			return ErrInvalidHumidityTolerance
		}
	}
	// ... аналогично для pH, EC, CO2
	return nil
}
