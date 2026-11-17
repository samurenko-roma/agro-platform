package repository

import (
	"context"

	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/planting"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type PlantingRepository interface {
	Save(ctx context.Context, p *gp.Planting) error
	GetByID(ctx context.Context, id vo.ID, ownerID vo.ID) (*gp.Planting, error)
	List(ctx context.Context, filter PlantingFilter) ([]*gp.Planting, error)
	Archive(ctx context.Context, id vo.ID) error
}

type PlantingFilter struct {
	OwnerID          vo.ID
	ProductionUnitID *vo.ID
	CultivatedItemID *vo.ID
	Status           *gp.PlantingStatus
	Archived         *bool
}
