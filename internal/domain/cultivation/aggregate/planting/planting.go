package planting

import (
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

// Planting — экземпляр выращивания: что (item/variant), где (unit),
// когда (plantedAt), по какому плану (planID, опционально).
type Planting struct {
	ev.BaseAggregate
	ID                  vo.ID
	OwnerID             vo.ID
	ProductionUnitID    vo.ID
	CultivatedItemID    vo.ID
	CultivatedVariantID *vo.ID
	PlanID              *vo.ID

	Status PlantingStatus

	PlantedAt         *time.Time
	ExpectedHarvestAt *time.Time
	ActualHarvestAt   *time.Time
	CompletedAt       *time.Time

	SeedsCount   *int
	SeedsWeightG *float64
	PlantCount   *int
	AreaM2       *float64
	Spacing      *Spacing

	// Stages — снапшот из GrowingPlan на момент создания.
	Stages []Stage

	// Затраты (агрегат, потом Expense)
	WaterLiters  *float64
	FertilizerKG *float64
	TotalCost    *float64

	// Урожай (агрегат, потом Harvest)
	HarvestedWeightKG *float64
	HarvestedCount    *int

	Notes    *string
	Metadata vo.Metadata

	CreatedAt  time.Time
	UpdatedAt  time.Time
	ArchivedAt *time.Time
}

// New создаёт Planting в статусе planned (или growing, если plantedAt задан и в прошлом).
func New(
	ownerID vo.ID,
	unitID vo.ID,
	itemID vo.ID,
	variantID *vo.ID,
	planID *vo.ID,
	plantedAt *time.Time,
) (*Planting, error) {
	if ownerID.IsZero() {
		return nil, ErrOwnerRequired
	}
	if unitID.IsZero() {
		return nil, ErrUnitRequired
	}
	if itemID.IsZero() {
		return nil, ErrItemRequired
	}

	now := time.Now()
	p := &Planting{
		ID:                  vo.NewID(),
		OwnerID:             ownerID,
		ProductionUnitID:    unitID,
		CultivatedItemID:    itemID,
		CultivatedVariantID: variantID,
		PlanID:              planID,
		Status:              PlantingPlanned,
		PlantedAt:           plantedAt,
		Stages:              make([]Stage, 0),
		Metadata:            vo.NewMetadata(),
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	p.AddEvent(NewPlanned(p.ID))
	return p, nil
}
