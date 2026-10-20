package cultivateditem

import (
	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

const (
	EventItemCreated           = "catalog.cultivated_item.created"
	EventItemRenamed           = "catalog.cultivated_item.renamed"
	EventGrowingProfileUpdated = "catalog.cultivated_item.growing_profile.updated"
	EventItemArchived          = "catalog.cultivated_item.archived"
	EventGrowingProfileCleared = "catalog.cultivated_item.growing_profile.cleared"
)

type GrowingProfileCleared struct {
	ev.BaseEvent
}

func NewGrowingProfileCleared(id vo.ID) GrowingProfileCleared {
	return GrowingProfileCleared{BaseEvent: ev.NewBaseEvent(id, EventGrowingProfileCleared)}
}

type ItemCreated struct {
	ev.BaseEvent
	Kind Kind
}

func NewItemCreated(id vo.ID, kind Kind) ItemCreated {
	return ItemCreated{
		BaseEvent: ev.NewBaseEvent(id, EventItemCreated),
		Kind:      kind,
	}
}

type ItemRenamed struct {
	ev.BaseEvent
}

func NewItemRenamed(id vo.ID) ItemRenamed {
	return ItemRenamed{BaseEvent: ev.NewBaseEvent(id, EventItemRenamed)}
}

type GrowingProfileUpdated struct {
	ev.BaseEvent
}

func NewGrowingProfileUpdated(id vo.ID) GrowingProfileUpdated {
	return GrowingProfileUpdated{BaseEvent: ev.NewBaseEvent(id, EventGrowingProfileUpdated)}
}

type ItemArchived struct {
	ev.BaseEvent
}

func NewItemArchived(id vo.ID) ItemArchived {
	return ItemArchived{BaseEvent: ev.NewBaseEvent(id, EventItemArchived)}
}
