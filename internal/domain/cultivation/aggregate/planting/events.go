package planting

import (
	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

const (
	EventPlanned    = "cultivation.planting.planned"
	EventStarted    = "cultivation.planting.started"
	EventFruiting   = "cultivation.planting.fruiting"
	EventHarvesting = "cultivation.planting.harvesting"
	EventCompleted  = "cultivation.planting.completed"
	EventFailed     = "cultivation.planting.failed"
	EventArchived   = "cultivation.planting.archived"
)

type Planned struct{ ev.BaseEvent }

func NewPlanned(id vo.ID) Planned { return Planned{ev.NewBaseEvent(id, EventPlanned)} }

type Started struct{ ev.BaseEvent }

func NewStarted(id vo.ID) Started { return Started{ev.NewBaseEvent(id, EventStarted)} }

type Fruiting struct{ ev.BaseEvent }

func NewFruiting(id vo.ID) Fruiting { return Fruiting{ev.NewBaseEvent(id, EventFruiting)} }

type Harvesting struct{ ev.BaseEvent }

func NewHarvesting(id vo.ID) Harvesting { return Harvesting{ev.NewBaseEvent(id, EventHarvesting)} }

type Completed struct{ ev.BaseEvent }

func NewCompleted(id vo.ID) Completed { return Completed{ev.NewBaseEvent(id, EventCompleted)} }

type Failed struct{ ev.BaseEvent }

func NewFailed(id vo.ID) Failed { return Failed{ev.NewBaseEvent(id, EventFailed)} }

type Archived struct{ ev.BaseEvent }

func NewArchived(id vo.ID) Archived { return Archived{ev.NewBaseEvent(id, EventArchived)} }
