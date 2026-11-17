package batch

import (
	"context"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type Detail struct {
	ID                  vo.ID          `json:"id"`
	ProductionUnitID    vo.ID          `json:"productionUnitId"`
	CultivatedItemID    vo.ID          `json:"cultivatedItemId"`
	CultivatedVariantID *vo.ID         `json:"cultivatedVariantId,omitempty"`
	PlanID              *vo.ID         `json:"planId,omitempty"`
	Status              string         `json:"status"`
	StartedAt           *time.Time     `json:"startedAt,omitempty"`
	ExpectedHarvestAt   *time.Time     `json:"expectedHarvestAt,omitempty"`
	ActualHarvestAt     *time.Time     `json:"actualHarvestAt,omitempty"`
	CompletedAt         *time.Time     `json:"completedAt,omitempty"`
	SeedsCount          *int           `json:"seedsCount,omitempty"`
	SeedsWeightG        *float64       `json:"seedsWeightG,omitempty"`
	PlantCount          *int           `json:"plantCount,omitempty"`
	AreaM2              *float64       `json:"areaM2,omitempty"`
	Spacing             *batch.Spacing `json:"spacing,omitempty"`
	Stages              []batch.Stage  `json:"stages"`
	WaterLiters         *float64       `json:"waterLiters,omitempty"`
	FertilizerKG        *float64       `json:"fertilizerKg,omitempty"`
	TotalCost           *float64       `json:"totalCost,omitempty"`
	HarvestedWeightKG   *float64       `json:"harvestedWeightKg,omitempty"`
	HarvestedCount      *int           `json:"harvestedCount,omitempty"`
	Notes               *string        `json:"notes,omitempty"`
	Metadata            vo.Metadata    `json:"metadata"`
	CreatedAt           time.Time      `json:"createdAt"`
	UpdatedAt           time.Time      `json:"updatedAt"`
	ArchivedAt          *time.Time     `json:"archivedAt,omitempty"`
}

type ProductionUnitShort struct {
	ID   vo.ID  `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

type CultivatedItemShort struct {
	ID   vo.ID  `json:"id"`
	Name string `json:"name"`
}

type CultivatedVariantShort struct {
	ID   vo.ID  `json:"id"`
	Name string `json:"name"`
}
type PlanShort struct {
	ID   vo.ID  `json:"id"`
	Name string `json:"name"`
}

type ListItem struct {
	ID                vo.ID                   `json:"id"`
	ProductionUnit    ProductionUnitShort     `json:"productionUnit"`
	CultivatedItem    CultivatedItemShort     `json:"cultivatedItem"`
	CultivatedVariant *CultivatedVariantShort `json:"cultivatedVariant,omitempty"`
	Plan              *PlanShort              `json:"plan,omitempty"`
	Status            string                  `json:"status"`
	StartedAt         *time.Time              `json:"startedAt,omitempty"`
	ExpectedHarvestAt *time.Time              `json:"expectedHarvestAt,omitempty"`
	AreaM2            *float64                `json:"areaM2,omitempty"`
}

type ListFilter struct {
	ProductionUnitID *vo.ID
	CultivatedItemID *vo.ID
	Status           *string
	Archived         *bool
}

type Projection interface {
	Get(ctx context.Context, id vo.ID, ownerID vo.ID) (*Detail, error)
	List(ctx context.Context, ownerID vo.ID, filter ListFilter) ([]ListItem, error)
}
