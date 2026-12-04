package repository

import (
	"context"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/timeline"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type TimelineFilter struct {
	OwnerID          vo.ID
	BatchID          *vo.ID
	ProductionUnitID *vo.ID
	// Before — курсорная пагинация: occurred_at < Before
	Before *time.Time
	Limit  int
}

type TimelineRepository interface {
	// Insert — идемпотентно (ON CONFLICT (source_type, source_id) DO NOTHING).
	Insert(ctx context.Context, item *timeline.Item, ownerID vo.ID, batchID, unitID *vo.ID) error
	// List — по batch/unit, курсорная пагинация (occurred_at DESC).
	List(ctx context.Context, filter TimelineFilter) ([]*timeline.Item, error)
}
