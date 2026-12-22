package iam

import (
	"context"
	"sync"

	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/organization"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/account/repository"
)

type membershipRepository struct {
	mu     sync.RWMutex
	byPair map[string]*organization.Membership
}

func NewMembershipRepository() domain.MembershipRepository {
	return &membershipRepository{byPair: make(map[string]*organization.Membership)}
}

func (r *membershipRepository) Save(ctx context.Context, m *organization.Membership) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byPair[m.UserID+":"+m.OrganizationID] = m
	return nil
}

func (r *membershipRepository) FindByUserAndOrganization(ctx context.Context, userID, orgID string) (*organization.Membership, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.byPair[userID+":"+orgID]
	if !ok {
		return nil, domain.ErrMembershipNotFound
	}
	return m, nil
}
func (r *membershipRepository) FindByUser(ctx context.Context, userID string) ([]*organization.Membership, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*organization.Membership, 0)
	for _, m := range r.byPair {
		if m.UserID == userID {
			out = append(out, m)
		}
	}
	return out, nil
}
