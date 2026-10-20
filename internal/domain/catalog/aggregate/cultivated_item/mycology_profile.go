package cultivateditem

import vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"

type MycologyProfile struct {
	Substrate             []string
	FruitingTemperature   vo.Range
	IncubationTemperature vo.Range
	Humidity              vo.Range
	LightRequirement      string
	FruitingWaves         int
	CycleDays             int
}

func (MycologyProfile) Kind() Kind { return KindMushroom }

func (m MycologyProfile) Validate() error {
	if m.CycleDays <= 0 {
		return ErrInvalidCycleDays
	}
	if m.FruitingWaves < 0 {
		return ErrInvalidFruitingWaves
	}
	if m.FruitingTemperature.Min > m.FruitingTemperature.Max {
		return ErrInvalidFruitingTemperature
	}
	if m.IncubationTemperature.Min > m.IncubationTemperature.Max {
		return ErrInvalidIncubationTemperature
	}
	if m.Humidity.Min > m.Humidity.Max {
		return ErrInvalidHumidity
	}
	return nil
}
