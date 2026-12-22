package repository

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/organization"
)

// OrganizationRepository интерфейс репозитория организаций
type OrganizationRepository interface {
	Save(ctx context.Context, org *organization.Organization) error
	FindByID(ctx context.Context, id string) (*organization.Organization, error)
	ListByUser(ctx context.Context, userID string) ([]*organization.Organization, error)
}

// OrganizationFilter фильтр для организаций
type OrganizationFilter struct {
	Search   string `json:"search,omitempty"`
	IsActive *bool  `json:"is_active,omitempty"`
	Limit    int    `json:"limit,omitempty"`
	Offset   int    `json:"offset,omitempty"`
}
