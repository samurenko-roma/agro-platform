package iam

import (
	"context"
	"sync"

	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/organization"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/account/repository"
)

type organizationRepository struct {
	mu          sync.RWMutex
	byID        map[string]*organization.Organization
	memberships domain.MembershipRepository
}

func NewOrganizationRepository(memberships domain.MembershipRepository) domain.OrganizationRepository {
	return &organizationRepository{
		byID:        make(map[string]*organization.Organization),
		memberships: memberships,
	}
}

func (r *organizationRepository) Save(ctx context.Context, org *organization.Organization) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[org.ID] = org
	return nil
}

func (r *organizationRepository) FindByID(ctx context.Context, id string) (*organization.Organization, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	org, ok := r.byID[id]
	if !ok {
		return nil, domain.ErrOrganizationNotFound
	}
	return org, nil
}

func (r *organizationRepository) ListByUser(ctx context.Context, userID string) ([]*organization.Organization, error) {
	memberships, err := r.memberships.FindByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]*organization.Organization, 0, len(memberships))
	for _, m := range memberships {
		if !m.IsActive {
			continue
		}
		org, ok := r.byID[m.OrganizationID]
		if !ok || !org.IsActive {
			continue
		}
		out = append(out, org)
	}
	return out, nil
}
