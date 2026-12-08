package batch

import (
	pl "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/pkg/utils"
)

type SpacingDTO struct {
	PlantDistanceCM      *float64 `json:"plantDistanceCm,omitempty"`
	RowDistanceCM        *float64 `json:"rowDistanceCm,omitempty"`
	PlantsPerSquareMeter *float64 `json:"plantsPerSquareMeter,omitempty"`
	DepthCM              *float64 `json:"depthCm,omitempty"`
}

type QuantityDTO struct {
	SeedsCount   *int     `json:"seedsCount,omitempty"`
	SeedsWeightG *float64 `json:"seedsWeightG,omitempty"`
	Count        *int     `json:"count,omitempty"`
	AreaM2       *float64 `json:"areaM2,omitempty"`
}

type CreateCommand struct {
	ProductionUnitID    vo.ID        `json:"productionUnitId" validate:"required"`
	CultivatedItemID    vo.ID        `json:"cultivatedItemId" validate:"required"`
	CultivatedVariantID *vo.ID       `json:"cultivatedVariantId,omitempty"`
	PlanID              *vo.ID       `json:"planId,omitempty"`
	StartedAt           *utils.Date  `json:"startedAt,omitempty"`
	Spacing             *SpacingDTO  `json:"spacing,omitempty"`
	Quantity            *QuantityDTO `json:"quantity,omitempty"`
}

type HarvestCommand struct {
	ID       vo.ID   `json:"id"`
	WeightKG float64 `json:"weight_kg"`
	Count    *int    `json:"count,omitempty"`
	Quality  *string `json:"quality,omitempty"`
}

type IDCommand struct {
	ID vo.ID `json:"id" validate:"required"`
}

func (s SpacingDTO) toDomain() *pl.Spacing {
	if s.PlantDistanceCM == nil && s.RowDistanceCM == nil && s.PlantsPerSquareMeter == nil && s.DepthCM == nil {
		return nil
	}
	return &pl.Spacing{
		PlantDistanceCM:      s.PlantDistanceCM,
		RowDistanceCM:        s.RowDistanceCM,
		PlantsPerSquareMeter: s.PlantsPerSquareMeter,
		DepthCM:              s.DepthCM,
	}
}
