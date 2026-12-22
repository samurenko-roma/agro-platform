package repository

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/organization"
)

// MembershipRepository интерфейс репозитория членств
type MembershipRepository interface {
	Save(ctx context.Context, membership *organization.Membership) error
	FindByUser(ctx context.Context, userID string) ([]*organization.Membership, error)
	FindByUserAndOrganization(ctx context.Context, userID, orgID string) (*organization.Membership, error)
}

// MembershipFilter фильтр для членств
type MembershipFilter struct {
	UserID         string                        `json:"user_id,omitempty"`
	OrganizationID string                        `json:"organization_id,omitempty"`
	Role           organization.OrganizationRole `json:"role,omitempty"`
	IsActive       *bool                         `json:"is_active,omitempty"`
	Limit          int                           `json:"limit,omitempty"`
	Offset         int                           `json:"offset,omitempty"`
}
