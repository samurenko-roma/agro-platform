package batch

import (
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
)

type Planned struct {
	ev.BaseEvent
	ProductionUnitID vo.ID
}

func NewPlanned(id vo.ID, unitID vo.ID) Planned {
	return Planned{BaseEvent: ev.NewBaseEvent(id, EventPlanned), ProductionUnitID: unitID}
}

type Started struct {
	ev.BaseEvent
	ProductionUnitID vo.ID
}

func NewStarted(id vo.ID, unitID vo.ID) Started {
	return Started{BaseEvent: ev.NewBaseEvent(id, EventStarted), ProductionUnitID: unitID}
}

type Fruiting struct {
	ev.BaseEvent
	ProductionUnitID vo.ID
}

func NewFruiting(id vo.ID, unitID vo.ID) Fruiting {
	return Fruiting{BaseEvent: ev.NewBaseEvent(id, EventFruiting), ProductionUnitID: unitID}
}

type Harvesting struct {
	ev.BaseEvent
	ProductionUnitID vo.ID
}

func NewHarvesting(id vo.ID, unitID vo.ID) Harvesting {
	return Harvesting{BaseEvent: ev.NewBaseEvent(id, EventHarvesting), ProductionUnitID: unitID}
}

type Completed struct {
	ev.BaseEvent
	ProductionUnitID vo.ID
}

func NewCompleted(id vo.ID, unitID vo.ID) Completed {
	return Completed{BaseEvent: ev.NewBaseEvent(id, EventCompleted), ProductionUnitID: unitID}
}

type Failed struct {
	ev.BaseEvent
	ProductionUnitID vo.ID
}

func NewFailed(id vo.ID, unitID vo.ID) Failed {
	return Failed{BaseEvent: ev.NewBaseEvent(id, EventFailed), ProductionUnitID: unitID}
}

type Archived struct{ ev.BaseEvent }

func NewArchived(id vo.ID) Archived {
	return Archived{ev.NewBaseEvent(id, EventArchived)}
}
