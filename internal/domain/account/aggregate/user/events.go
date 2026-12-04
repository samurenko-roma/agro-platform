package user

import (
	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

const (
	EventChangeOrg = "iam.org.changed"
)

func init() {
	ev.Register(EventChangeOrg, func() ev.DomainEvent { return &ChangeOrganization{} })
}

type ChangeOrganization struct {
	ev.BaseEvent
	OrgId vo.ID
}

func NewChangeOrganization(
	user vo.ID,
	org vo.ID,
) *ChangeOrganization {
	return &ChangeOrganization{
		BaseEvent: ev.NewBaseEvent(user, EventChangeOrg),
		OrgId:     org,
	}
}
