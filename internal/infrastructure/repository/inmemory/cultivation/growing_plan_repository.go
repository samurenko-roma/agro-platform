package cultivation

import (
	"context"
	"sync"

	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/growing_plan"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type growingPlanRepository struct {
	mu   sync.RWMutex
	byID map[vo.ID]*gp.GrowingPlan
}

func NewGrowingPlanRepository() domain.GrowingPlanRepository {
	return &growingPlanRepository{byID: make(map[vo.ID]*gp.GrowingPlan)}
}

func (r *growingPlanRepository) Save(ctx context.Context, plan *gp.GrowingPlan) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[plan.ID] = plan
	return nil
}

func (r *growingPlanRepository) GetByID(ctx context.Context, id vo.ID, ownerID vo.ID) (*gp.GrowingPlan, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.byID[id]
	if !ok || p.OwnerID != ownerID {
		return nil, domain.ErrGrowingPlanNotFound
	}
	return p, nil
}
