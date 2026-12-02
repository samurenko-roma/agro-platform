package growingplan

import (
	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

const (
	EventPlanCreated  = "cultivation.growing_plan.created"
	EventPlanArchived = "cultivation.growing_plan.archived"
	EventStageAdded   = "cultivation.growing_plan.stage.added"
	EventStageUpdated = "cultivation.growing_plan.stage.updated"
	EventStageRemoved = "cultivation.growing_plan.stage.removed"
)

func init() {
	ev.Register(EventPlanCreated, func() ev.DomainEvent { return &PlanCreated{} })
	ev.Register(EventPlanArchived, func() ev.DomainEvent { return &PlanArchived{} })
	ev.Register(EventStageAdded, func() ev.DomainEvent { return &StageAdded{} })
	ev.Register(EventStageUpdated, func() ev.DomainEvent { return &StageUpdated{} })
	ev.Register(EventStageRemoved, func() ev.DomainEvent { return &StageRemoved{} })
}

type PlanCreated struct{ ev.BaseEvent }

func NewPlanCreated(id vo.ID) PlanCreated {
	return PlanCreated{ev.NewBaseEvent(id, EventPlanCreated)}
}

type PlanArchived struct{ ev.BaseEvent }

func NewPlanArchived(id vo.ID) PlanArchived {
	return PlanArchived{ev.NewBaseEvent(id, EventPlanArchived)}
}

type StageAdded struct {
	ev.BaseEvent
	StageID string
}

func NewStageAdded(planID vo.ID, stageID string) StageAdded {
	return StageAdded{
		BaseEvent: ev.NewBaseEvent(planID, EventStageAdded),
		StageID:   stageID,
	}
}

type StageUpdated struct {
	ev.BaseEvent
	StageID string
}

func NewStageUpdated(planID vo.ID, stageID string) StageUpdated {
	return StageUpdated{
		BaseEvent: ev.NewBaseEvent(planID, EventStageUpdated),
		StageID:   stageID,
	}
}

type StageRemoved struct {
	ev.BaseEvent
	StageID string
}

func NewStageRemoved(planID vo.ID, stageID string) StageRemoved {
	return StageRemoved{
		BaseEvent: ev.NewBaseEvent(planID, EventStageRemoved),
		StageID:   stageID,
	}
}
