package cultivation

import (
	"context"
	"slices"
	"sync"

	b "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type batchRepository struct {
	mu   sync.RWMutex
	byID map[vo.ID]*b.Batch
	// advisory locks — просто набор ключей (в in-memory не нужны, но интерфейс требует)
	locks map[int64]bool
}

func NewBatchRepository() domain.BatchRepository {
	return &batchRepository{
		byID:  make(map[vo.ID]*b.Batch),
		locks: make(map[int64]bool),
	}
}

func (r *batchRepository) Save(ctx context.Context, batch *b.Batch) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[batch.ID] = batch
	return nil
}

func (r *batchRepository) GetByID(ctx context.Context, id vo.ID, ownerID vo.ID) (*b.Batch, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	batch, ok := r.byID[id]
	if !ok || batch.OwnerID != ownerID {
		return nil, domain.ErrBatchNotFound
	}
	return batch, nil
}

func (r *batchRepository) List(ctx context.Context, filter domain.BatchFilter) ([]*b.Batch, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*b.Batch, 0, len(r.byID))
	for _, batch := range r.byID {
		if filter.OwnerID != nil && batch.OwnerID != *filter.OwnerID {
			continue
		}
		if filter.ProductionUnitID != nil && batch.ProductionUnitID != *filter.ProductionUnitID {
			continue
		}
		if filter.CultivatedItemID != nil && batch.CultivatedItemID != *filter.CultivatedItemID {
			continue
		}
		if filter.Archived != nil {
			isArchived := batch.ArchivedAt != nil
			if isArchived != *filter.Archived {
				continue
			}
		}
		if len(filter.Statuses) > 0 && !slices.Contains(filter.Statuses, batch.Status) {
			continue
		}
		out = append(out, batch)
	}
	return out, nil
}

func (r *batchRepository) AcquireAdvisoryXactLock(ctx context.Context, key int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.locks[key] {
		return false, nil
	}
	r.locks[key] = true
	return true, nil
}

func (r *batchRepository) ReleaseAdvisoryLock(ctx context.Context, key int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.locks, key)
	return nil
}
