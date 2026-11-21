package location

import (
	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

const EventLocationCreated = "weather.location.created"

type LocationCreated struct{ ev.BaseEvent }

func NewLocationCreated(id vo.ID) LocationCreated {
	return LocationCreated{ev.NewBaseEvent(id, EventLocationCreated)}
}
