package growingplan

import (
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

// GrowingPlan — шаблон (план) выращивания для item/variant.
//
// Не путать с Planting: GrowingPlan — «как выращивать» (этапы, операции,
// ресурсы), Planting — «что выращивается на конкретной грядке» (экземпляр,
// который может ссылаться на GrowingPlan).
type GrowingPlan struct {
	ev.BaseAggregate
	ID                  vo.ID
	OwnerID             vo.ID
	CultivatedItemID    vo.ID
	CultivatedVariantID *vo.ID // опционально

	Name        string
	Description *string

	Stages []Stage

	// Расчётные (кэш, вычисляются при Recalculate)
	EstimatedDurationDays *int     `json:"estimatedDurationDays,omitempty"`
	EstimatedCost         *float64 `json:"estimatedCost,omitempty"`

	Metadata   vo.Metadata
	CreatedAt  time.Time
	UpdatedAt  time.Time
	ArchivedAt *time.Time
}

// New создаёт пустой план (без этапов).
func New(
	ownerID vo.ID,
	itemID vo.ID,
	variantID *vo.ID,
	name string,
) (*GrowingPlan, error) {
	if ownerID.IsZero() {
		return nil, ErrOwnerRequired
	}
	if itemID.IsZero() {
		return nil, ErrItemRequired
	}
	if name == "" {
		return nil, ErrNameRequired
	}

	now := time.Now()
	plan := &GrowingPlan{
		ID:                  vo.NewID(),
		OwnerID:             ownerID,
		CultivatedItemID:    itemID,
		CultivatedVariantID: variantID,
		Name:                name,
		Stages:              make([]Stage, 0),
		Metadata:            vo.NewMetadata(),
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	plan.AddEvent(NewPlanCreated(plan.ID))
	return plan, nil
}
