package operations

import (
	"context"
	"sync"

	oe "github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/operation_event"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/operations/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type operationRepository struct {
	mu   sync.RWMutex
	byID map[vo.ID]*oe.OperationEvent
}

func NewOperationRepository() domain.OperationRepository {
	return &operationRepository{byID: make(map[vo.ID]*oe.OperationEvent)}
}

func (r *operationRepository) Save(ctx context.Context, e *oe.OperationEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[e.ID] = e
	return nil
}

func (r *operationRepository) GetByID(ctx context.Context, id, ownerID vo.ID) (*oe.OperationEvent, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.byID[id]
	if !ok || e.OwnerID != ownerID {
		return nil, domain.ErrOperationNotFound // TODO: уточнить имя
	}
	return e, nil
}

func (r *operationRepository) List(ctx context.Context, filter domain.OperationFilter) ([]*oe.OperationEvent, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*oe.OperationEvent, 0, len(r.byID))
	for _, e := range r.byID {
		if !filter.OwnerID.IsZero() && e.OwnerID != filter.OwnerID {
			continue
		}
		if filter.BatchID != nil && (e.BatchID == nil || *e.BatchID != *filter.BatchID) {
			continue
		}
		if filter.ProductionUnitID != nil && (e.ProductionUnitID == nil || *e.ProductionUnitID != *filter.ProductionUnitID) {
			continue
		}
		//if filter.Type != nil && (e.Type == nil || *e.Type != *filter.Type) {
		//	continue
		//}
		if filter.From != nil && e.Timestamp.Before(*filter.From) {
			continue
		}
		if filter.To != nil && e.Timestamp.After(*filter.To) {
			continue
		}
		out = append(out, e)
	}
	return out, nil
}
