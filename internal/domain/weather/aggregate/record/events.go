package record

import (
	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

const EventRecordCreated = "weather.record.created"

type RecordCreated struct {
	ev.BaseEvent
	Kind Kind
}

func NewRecordCreated(id vo.ID, kind Kind) RecordCreated {
	return RecordCreated{
		BaseEvent: ev.NewBaseEvent(id, EventRecordCreated),
		Kind:      kind,
	}
}
