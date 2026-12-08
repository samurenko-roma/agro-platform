package batch

import (
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

const (
	EventPlanned    = "cultivation.batch.planned"
	EventStarted    = "cultivation.batch.started"
	EventFruiting   = "cultivation.batch.fruiting"
	EventHarvesting = "cultivation.batch.harvesting"
	EventCompleted  = "cultivation.batch.completed"
	EventFailed     = "cultivation.batch.failed"
	EventArchived   = "cultivation.batch.archived"
	EventHarvested  = "cultivation.batch.harvested"
)

func init() {
	ev.Register(EventPlanned, func() ev.DomainEvent { return &Planned{} })
	ev.Register(EventStarted, func() ev.DomainEvent { return &Started{} })
	ev.Register(EventFruiting, func() ev.DomainEvent { return &Fruiting{} })
	ev.Register(EventHarvesting, func() ev.DomainEvent { return &Harvesting{} })
	ev.Register(EventCompleted, func() ev.DomainEvent { return &Completed{} })
	ev.Register(EventFailed, func() ev.DomainEvent { return &Failed{} })
	ev.Register(EventArchived, func() ev.DomainEvent { return &Archived{} })
	ev.Register(EventHarvested, func() ev.DomainEvent { return &Harvested{} })
}

type Planned struct {
	ev.BaseEvent
	ProductionUnitID vo.ID
	OwnerId          vo.ID
}

func NewPlanned(id vo.ID, unitID vo.ID, ownerId vo.ID) *Planned {
	return &Planned{BaseEvent: ev.NewBaseEvent(id, EventPlanned), ProductionUnitID: unitID, OwnerId: ownerId}
}

type Started struct {
	ev.BaseEvent
	ProductionUnitID vo.ID
	Stages           []Stage
	OwnerId          vo.ID
}

func NewStarted(id, unitID vo.ID, ownerId vo.ID, stages []Stage) *Started {
	return &Started{
		BaseEvent:        ev.NewBaseEvent(id, EventStarted),
		ProductionUnitID: unitID,
		OwnerId:          ownerId,
		Stages:           stages,
	}
}

type Fruiting struct {
	ev.BaseEvent
	ProductionUnitID vo.ID
	OwnerId          vo.ID
}

func NewFruiting(id vo.ID, unitID vo.ID, ownerId vo.ID) *Fruiting {
	return &Fruiting{BaseEvent: ev.NewBaseEvent(id, EventFruiting), ProductionUnitID: unitID, OwnerId: ownerId}
}

type Harvesting struct {
	ev.BaseEvent
	ProductionUnitID vo.ID
	OwnerId          vo.ID
}

func NewHarvesting(id vo.ID, unitID vo.ID, ownerId vo.ID) *Harvesting {
	return &Harvesting{BaseEvent: ev.NewBaseEvent(id, EventHarvesting), ProductionUnitID: unitID, OwnerId: ownerId}
}

type Completed struct {
	ev.BaseEvent
	ProductionUnitID vo.ID
	OwnerId          vo.ID
}

func NewCompleted(id vo.ID, unitID vo.ID, ownerId vo.ID) *Completed {
	return &Completed{BaseEvent: ev.NewBaseEvent(id, EventCompleted), ProductionUnitID: unitID, OwnerId: ownerId}
}

type Failed struct {
	ev.BaseEvent
	ProductionUnitID vo.ID
	OwnerId          vo.ID
}

func NewFailed(id vo.ID, unitID vo.ID, ownerId vo.ID) *Failed {
	return &Failed{BaseEvent: ev.NewBaseEvent(id, EventFailed), ProductionUnitID: unitID, OwnerId: ownerId}
}

type Archived struct{ ev.BaseEvent }

func NewArchived(id vo.ID) *Archived {
	return &Archived{ev.NewBaseEvent(id, EventArchived)}
}

type Harvested struct {
	ev.BaseEvent
	ProductionUnitID vo.ID
	OwnerId          vo.ID
	WeightKG         float64
	Count            *int
	Quality          *string
	HarvestedAt      time.Time
}

func NewHarvested(id, unitID vo.ID, ownerId vo.ID, weightKG float64, count *int, quality *string, at time.Time) *Harvested {
	return &Harvested{
		BaseEvent:        ev.NewBaseEvent(id, EventHarvested),
		ProductionUnitID: unitID,
		OwnerId:          ownerId,
		WeightKG:         weightKG,
		Count:            count,
		Quality:          quality,
		HarvestedAt:      at,
	}
}
