package cultivatedvariant

import vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"

type StrainProfile struct {
	Substrate           []string
	FruitingTempRange   vo.Range
	YieldPerKgSubstrate float64
	CycleDays           int
}

func (StrainProfile) Type() VariantType { return VariantTypeStrain }

func (s StrainProfile) Validate() error {
	if s.YieldPerKgSubstrate < 0 {
		return ErrInvalidYield
	}
	if s.CycleDays <= 0 {
		return ErrInvalidCycleDays
	}
	if s.FruitingTempRange.Min > s.FruitingTempRange.Max {
		return ErrInvalidFruitingTemperature
	}
	return nil
}
