package catalog

import (
	"context"
	"strings"
	"sync"

	cultivateditem "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type cultivatedItemRepository struct {
	mu   sync.RWMutex
	byID map[vo.ID]*cultivateditem.CultivatedItem
}

func NewCultivatedItemRepository() domain.CultivatedItemRepository {
	return &cultivatedItemRepository{byID: make(map[vo.ID]*cultivateditem.CultivatedItem)}
}

func (r *cultivatedItemRepository) Save(ctx context.Context, item *cultivateditem.CultivatedItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[item.ID] = item
	return nil
}

func (r *cultivatedItemRepository) GetByID(ctx context.Context, id vo.ID) (*cultivateditem.CultivatedItem, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.byID[id]
	if !ok {
		return nil, ErrCultivatedItemNotFound
	}
	return item, nil
}

func (r *cultivatedItemRepository) GetByKind(ctx context.Context, kind cultivateditem.Kind) ([]*cultivateditem.CultivatedItem, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*cultivateditem.CultivatedItem, 0)
	for _, item := range r.byID {
		if item.Kind == kind {
			out = append(out, item)
		}
	}
	return out, nil
}

func (r *cultivatedItemRepository) GetAll(ctx context.Context) ([]*cultivateditem.CultivatedItem, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*cultivateditem.CultivatedItem, 0, len(r.byID))
	for _, item := range r.byID {
		out = append(out, item)
	}
	return out, nil
}

func (r *cultivatedItemRepository) Exists(ctx context.Context, name string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, item := range r.byID {
		if strings.EqualFold(item.Name, name) {
			return true, nil
		}
	}
	return false, nil
}

func (r *cultivatedItemRepository) Archive(ctx context.Context, id vo.ID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.byID[id]
	if !ok {
		return ErrCultivatedItemNotFound
	}
	return item.Archive()
}

// Snapshot — только для тестов.
func (r *cultivatedItemRepository) Snapshot() []*cultivateditem.CultivatedItem {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*cultivateditem.CultivatedItem, 0, len(r.byID))
	for _, item := range r.byID {
		out = append(out, item)
	}
	return out
}
