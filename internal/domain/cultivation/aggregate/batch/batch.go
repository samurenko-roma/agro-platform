package batch

import (
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

// Batch — экземпляр выращивания: что (item/variant), где (unit),
// когда (plantedAt), по какому плану (planID, опционально).
type Batch struct {
	ev.BaseAggregate
	ID                  vo.ID
	OwnerID             vo.ID
	ProductionUnitID    vo.ID
	CultivatedItemID    vo.ID
	CultivatedVariantID *vo.ID
	PlanID              *vo.ID

	Status BatchStatus

	StartedAt         *time.Time
	ExpectedHarvestAt *time.Time
	ActualHarvestAt   *time.Time
	CompletedAt       *time.Time

	AccumulatedGDD *float64
	LastGDDCalcAt  *time.Time

	SeedsCount   *int
	SeedsWeightG *float64
	Count        *int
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

// New создаёт Batch в статусе planned (или growing, если startedAt задан и в прошлом).
func New(
	ownerID vo.ID,
	unitID vo.ID,
	itemID vo.ID,
	variantID *vo.ID,
	planID *vo.ID,
	startedAt *time.Time,
) (*Batch, error) {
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
	p := &Batch{
		ID:                  vo.NewID(),
		OwnerID:             ownerID,
		ProductionUnitID:    unitID,
		CultivatedItemID:    itemID,
		CultivatedVariantID: variantID,
		PlanID:              planID,
		StartedAt:           startedAt,
		Stages:              make([]Stage, 0),
		Metadata:            vo.NewMetadata(),
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	if startedAt != nil && startedAt.Before(now) {
		p.Status = BatchGrowing
		p.AddEvent(NewStarted(p.ID, p.ProductionUnitID, ownerID, p.Stages))
	} else {
		p.Status = BatchPlanned
		p.AddEvent(NewPlanned(p.ID, p.ProductionUnitID, ownerID))
	}

	return p, nil
}
