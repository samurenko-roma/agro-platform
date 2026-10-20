package cultivatedvariant

type GrowthProfile struct {
	MinHeightCM      *float64
	MaxHeightCM      *float64
	RootDepthCM      *float64
	CanopyDiameterCM *float64
	Determinate      bool
	SupportsPruning  bool
	SupportsTrellis  bool
}

func (g GrowthProfile) Validate() error {
	if g.MinHeightCM != nil && g.MaxHeightCM != nil {
		if *g.MinHeightCM > *g.MaxHeightCM {
			return ErrInvalidHeightRange
		}
	}
	return nil
}
