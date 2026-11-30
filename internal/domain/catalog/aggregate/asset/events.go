package asset

import (
	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

const (
	EventCreated        = "catalog.asset.created"
	EventProfileUpdated = "catalog.asset.profile_updated"
	EventArchived       = "catalog.asset.archived"
)

type AssetCreated struct {
	ev.BaseEvent
	Type Type
}

func NewAssetCreated(id vo.ID, t Type) AssetCreated {
	return AssetCreated{BaseEvent: ev.NewBaseEvent(id, EventCreated), Type: t}
}

type AssetProfileUpdated struct{ ev.BaseEvent }

func NewAssetProfileUpdated(id vo.ID) AssetProfileUpdated {
	return AssetProfileUpdated{ev.NewBaseEvent(id, EventProfileUpdated)}
}

type AssetArchived struct{ ev.BaseEvent }

func NewAssetArchived(id vo.ID) AssetArchived {
	return AssetArchived{ev.NewBaseEvent(id, EventArchived)}
}
