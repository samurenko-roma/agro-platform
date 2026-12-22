package iam

import (
	"context"
	"sync"

	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/user"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/account/repository"
)

type userRepository struct {
	mu         sync.RWMutex
	byID       map[string]*user.User
	byEmail    map[string]*user.User
	byUsername map[string]*user.User
}

func NewUserRepository() domain.UserRepository {
	return &userRepository{
		byID:       make(map[string]*user.User),
		byEmail:    make(map[string]*user.User),
		byUsername: make(map[string]*user.User),
	}
}

func (r *userRepository) Save(ctx context.Context, u *user.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[u.ID] = u
	r.byEmail[u.Email] = u
	r.byUsername[u.Username] = u
	return nil
}

func (r *userRepository) Update(ctx context.Context, u *user.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.byID[u.ID]; !ok {
		return domain.ErrUserNotFound
	}
	r.byID[u.ID] = u
	r.byEmail[u.Email] = u
	r.byUsername[u.Username] = u
	return nil
}

func (r *userRepository) FindByID(ctx context.Context, id string) (*user.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.byID[id]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	return u, nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.byEmail[email]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	return u, nil
}

func (r *userRepository) FindByUsername(ctx context.Context, username string) (*user.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.byUsername[username]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	return u, nil
}
