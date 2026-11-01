package cultivateditem

import vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"

type AgronomyProfile struct {
	ThermalRequirements ThermalRequirements
	Tolerance           Tolerance
	WaterRequirement    WaterRequirement
	LightRequirement    LightRequirement
	PhenophaseGDD       []PhenophaseGDD
	Maturity            vo.Maturity
}

func (AgronomyProfile) Kind() Kind { return KindPlant }

func (a AgronomyProfile) Validate() error {
	if a.ThermalRequirements.BaseTemperature > a.ThermalRequirements.UpperTemperature {
		return ErrInvalidThermalRange
	}
	if !a.Tolerance.Temperature.IsValid() {
		return ErrInvalidTemperatureTolerance
	}
	if !a.Tolerance.Humidity.IsValid() {
		return ErrInvalidHumidityTolerance
	}
	if a.WaterRequirement.DailyNeedMin > a.WaterRequirement.DailyNeedOpt {
		return ErrInvalidWaterRange
	}
	if a.LightRequirement.PPFDMin > a.LightRequirement.PPFDOpt {
		return ErrInvalidPPFDRange
	}
	if a.LightRequirement.DayLengthMin > a.LightRequirement.DayLengthOpt {
		return ErrInvalidDayLengthRange
	}
	if a.Maturity.DaysToHarvest != nil && *a.Maturity.DaysToHarvest < 0 {
		return ErrInvalidMaturity
	}
	return nil
}

type ThermalRequirements struct {
	BaseTemperature  float64
	UpperTemperature float64
}

type Tolerance struct {
	Temperature vo.Range
	Humidity    vo.Range
}

type WaterRequirement struct {
	DailyNeedMin float64
	DailyNeedOpt float64
}

type LightRequirement struct {
	PPFDMin         int
	PPFDOpt         int
	DayLengthMin    int8
	DayLengthOpt    int8
	PhotoperiodType string
}

type PhenophaseGDD struct {
	Code        string
	Name        string
	GDDRequired float64
	Description string
	IsCritical  bool
}
