package planting

// Spacing — схема посадки/содержания. Относится к конкретному Planting,
// а не к сорту (у сорта может быть рекомендованная, у посева — фактическая).
type Spacing struct {
	PlantDistanceCM      *float64 `json:"plantDistanceCm,omitempty"`
	RowDistanceCM        *float64 `json:"rowDistanceCm,omitempty"`
	PlantsPerSquareMeter *float64 `json:"plantsPerSquareMeter,omitempty"`
	DepthCM              *float64 `json:"depthCm,omitempty"`
}

func (s Spacing) Validate() error {
	if s.PlantDistanceCM != nil && *s.PlantDistanceCM < 0 {
		return ErrInvalidSpacing
	}
	if s.RowDistanceCM != nil && *s.RowDistanceCM < 0 {
		return ErrInvalidSpacing
	}
	if s.PlantsPerSquareMeter != nil && *s.PlantsPerSquareMeter < 0 {
		return ErrInvalidSpacing
	}
	if s.DepthCM != nil && *s.DepthCM < 0 {
		return ErrInvalidSpacing
	}
	return nil
}
