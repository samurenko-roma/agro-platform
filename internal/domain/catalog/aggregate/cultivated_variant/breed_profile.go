package cultivatedvariant

type BreedProfile struct {
	AverageWeightKg float64
	MilkYieldL      float64
	MaturityAgeDays int
	Origin          string
}

func (BreedProfile) Type() VariantType { return VariantTypeBreed }

func (b BreedProfile) Validate() error {
	if b.AverageWeightKg < 0 {
		return ErrInvalidAverageWeight
	}
	if b.MilkYieldL < 0 {
		return ErrInvalidMilkYield
	}
	if b.MaturityAgeDays < 0 {
		return ErrInvalidMaturityAge
	}
	return nil
}
