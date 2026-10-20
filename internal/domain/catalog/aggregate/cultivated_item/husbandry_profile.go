package cultivateditem

type HusbandryProfile struct {
	FeedType        string
	FeedingPerDay   int
	WaterPerDayL    float64
	AverageWeightKg float64
	MaturityAgeDays int
	Productivity    Productivity
	SpacePerHeadM2  float64
}

func (HusbandryProfile) Kind() Kind { return KindAnimal }

func (h HusbandryProfile) Validate() error {
	if h.FeedingPerDay < 0 {
		return ErrInvalidFeedingPerDay
	}
	if h.WaterPerDayL < 0 {
		return ErrInvalidWaterPerDay
	}
	if h.AverageWeightKg < 0 {
		return ErrInvalidAverageWeight
	}
	if h.MaturityAgeDays < 0 {
		return ErrInvalidMaturityAge
	}
	if h.SpacePerHeadM2 < 0 {
		return ErrInvalidSpacePerHead
	}
	if h.Productivity.Amount < 0 {
		return ErrInvalidProductivity
	}
	return nil
}

type Productivity struct {
	Type   string // "milk", "meat", "eggs", "wool"
	Unit   string // "л/день", "кг", "шт/день"
	Amount float64
}
