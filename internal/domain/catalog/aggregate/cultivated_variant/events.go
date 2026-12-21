package cultivatedvariant

import (
	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

const (
	EventVariantCreated   = "catalog.cultivated_variant.created"
	EventMaturityUpdated  = "catalog.cultivated_variant.maturity.updated"
	EventGrowthUpdated    = "catalog.cultivated_variant.growth.updated"
	EventSpacingUpdated   = "catalog.cultivated_variant.spacing.updated"
	EventHarvestUpdated   = "catalog.cultivated_variant.harvest.updated"
	EventYieldUpdated     = "catalog.cultivated_variant.yield.updated"
	EventToleranceUpdated = "catalog.cultivated_variant.tolerance.updated"
	EventVariantArchived  = "catalog.cultivated_variant.archived"
)

func init() {
	ev.Register(EventVariantCreated, func() ev.DomainEvent { return &VariantCreated{} })
	ev.Register(EventVariantArchived, func() ev.DomainEvent { return &VariantArchived{} })
}

type VariantCreated struct {
	ev.BaseEvent
	Variant VariantType
}

func NewVariantCreated(id vo.ID, variant VariantType) VariantCreated {
	return VariantCreated{
		BaseEvent: ev.NewBaseEvent(id, EventVariantCreated),
		Variant:   variant,
	}
}

type VariantArchived struct {
	ev.BaseEvent
}

func NewVariantArchived(id vo.ID) VariantArchived {
	return VariantArchived{BaseEvent: ev.NewBaseEvent(id, EventVariantArchived)}
}
