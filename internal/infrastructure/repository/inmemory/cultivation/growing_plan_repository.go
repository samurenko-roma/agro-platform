package cultivation

import (
	"context"

	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/growing_plan"
	"github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type growingPlanRepository struct {
}

func (g growingPlanRepository) Save(ctx context.Context, plan *gp.GrowingPlan) error {
	//TODO implement me
	panic("implement me")
}

func (g growingPlanRepository) GetByID(ctx context.Context, id vo.ID, ownerID vo.ID) (*gp.GrowingPlan, error) {
	//TODO implement me
	panic("implement me")
}

func (g growingPlanRepository) List(ctx context.Context, filter repository.GrowingPlanFilter) ([]*gp.GrowingPlan, error) {
	//TODO implement me
	panic("implement me")
}

func (g growingPlanRepository) Archive(ctx context.Context, id vo.ID) error {
	//TODO implement me
	panic("implement me")
}

func NewGrowingPlanRepository() repository.GrowingPlanRepository {
	return &growingPlanRepository{}
}
