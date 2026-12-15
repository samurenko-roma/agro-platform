package repository

import (
	"context"

	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type BatchRepository interface {
	Save(ctx context.Context, p *gp.Batch) error
	GetByID(ctx context.Context, id vo.ID, ownerID vo.ID) (*gp.Batch, error)
	List(ctx context.Context, filter BatchFilter) ([]*gp.Batch, error)
	Archive(ctx context.Context, id vo.ID) error
	AcquireAdvisoryXactLock(ctx context.Context, key int64) (bool, error)
	ReleaseAdvisoryLock(ctx context.Context, key int64) error
}

type BatchFilter struct {
	OwnerID          *vo.ID
	ProductionUnitID *vo.ID
	CultivatedItemID *vo.ID
	Archived         *bool
	Statuses         []gp.BatchStatus
}
