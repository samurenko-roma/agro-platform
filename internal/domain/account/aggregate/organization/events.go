package organization

import (
	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

const EventOrganizationCreated = "account.organization.created"

func init() {
	ev.Register(EventOrganizationCreated, func() ev.DomainEvent { return &OrganizationCreated{} })
}

type OrganizationCreated struct {
	ev.BaseEvent
	Location *vo.Geometry
}

func NewOrganizationCreated(id vo.ID, loc *vo.Geometry) OrganizationCreated {
	return OrganizationCreated{BaseEvent: ev.NewBaseEvent(id, EventOrganizationCreated), Location: loc}
}
