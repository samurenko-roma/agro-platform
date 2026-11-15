package repository

import (
	"context"

	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/growing_plan"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type GrowingPlanRepository interface {
	Save(ctx context.Context, plan *gp.GrowingPlan) error
	GetByID(ctx context.Context, id vo.ID, ownerID vo.ID) (*gp.GrowingPlan, error)
	List(ctx context.Context, filter GrowingPlanFilter) ([]*gp.GrowingPlan, error)
	Archive(ctx context.Context, id vo.ID) error
}

type GrowingPlanFilter struct {
	OwnerID             vo.ID
	CultivatedItemID    *vo.ID
	CultivatedVariantID *vo.ID
	Archived            *bool // nil = только неархивные (по умолчанию)
}
