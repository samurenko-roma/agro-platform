package cultivatedvariant

type HarvestMode string

const (
	SingleHarvest     HarvestMode = "SINGLE"
	MultiHarvest      HarvestMode = "MULTI"
	ContinuousHarvest HarvestMode = "CONTINUOUS"
)

type HarvestProfile struct {
	Mode                 HarvestMode
	ExpectedHarvestCount *int
	HarvestWindowDays    *int
}

func (h HarvestProfile) Validate() error {
	if h.Mode == "" {
		return ErrInvalidHarvestMode
	}
	if h.ExpectedHarvestCount != nil && *h.ExpectedHarvestCount < 0 {
		return ErrInvalidHarvestCount
	}
	if h.HarvestWindowDays != nil && *h.HarvestWindowDays < 0 {
		return ErrInvalidHarvestWindow
	}
	return nil
}
