package operations

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/timeline"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/operations/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type timelineEntry struct {
	item    *timeline.Item
	ownerID vo.ID
	batchID *vo.ID
	unitID  *vo.ID
}

type timelineRepository struct {
	mu    sync.RWMutex
	byKey map[string]*timelineEntry
	byID  map[vo.ID]*timelineEntry
}

func NewTimelineRepository() domain.TimelineRepository {
	return &timelineRepository{
		byKey: make(map[string]*timelineEntry),
		byID:  make(map[vo.ID]*timelineEntry),
	}
}

func (r *timelineRepository) Insert(ctx context.Context, item *timeline.Item, ownerID vo.ID, batchID, unitID *vo.ID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := fmt.Sprintf("%s:%s", item.Source, item.ReferenceID)
	if _, exists := r.byKey[key]; exists {
		return nil // идемпотентно
	}
	entry := &timelineEntry{item: item, ownerID: ownerID, batchID: batchID, unitID: unitID}
	r.byKey[key] = entry
	r.byID[item.ID] = entry
	return nil
}

func (r *timelineRepository) List(ctx context.Context, filter domain.TimelineFilter) ([]*timeline.Item, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*timeline.Item, 0)
	for _, entry := range r.byID {
		if !filter.OwnerID.IsZero() && entry.ownerID != filter.OwnerID {
			continue
		}
		if filter.BatchID != nil && (entry.batchID == nil || *entry.batchID != *filter.BatchID) {
			continue
		}
		if filter.ProductionUnitID != nil && (entry.unitID == nil || *entry.unitID != *filter.ProductionUnitID) {
			continue
		}
		if filter.Before != nil && !entry.item.Timestamp.Before(*filter.Before) {
			continue
		}
		out = append(out, entry.item)
	}
	// Сортировка по OccurredAt DESC (курсорная пагинация).
	sort.Slice(out, func(i, j int) bool {
		return out[i].Timestamp.After(out[j].Timestamp)
	})
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}
