package material

import (
	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

const (
	EventCreated        = "catalog.material.created"
	EventProfileUpdated = "catalog.material.profile_updated"
	EventArchived       = "catalog.material.archived"
)

type MaterialCreated struct {
	ev.BaseEvent
	Type Type
}

func NewMaterialCreated(id vo.ID, t Type) MaterialCreated {
	return MaterialCreated{BaseEvent: ev.NewBaseEvent(id, EventCreated), Type: t}
}

type MaterialProfileUpdated struct{ ev.BaseEvent }

func NewMaterialProfileUpdated(id vo.ID) MaterialProfileUpdated {
	return MaterialProfileUpdated{ev.NewBaseEvent(id, EventProfileUpdated)}
}

type MaterialArchived struct{ ev.BaseEvent }

func NewMaterialArchived(id vo.ID) MaterialArchived {
	return MaterialArchived{ev.NewBaseEvent(id, EventArchived)}
}
