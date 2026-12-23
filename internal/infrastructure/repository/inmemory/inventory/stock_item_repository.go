package inventory

import (
	"context"
	"sync"

	si "github.com/samurenkoroma/agro-platform/internal/domain/inventory/aggregate/stock_item"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/inventory/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type stockItemRepository struct {
	mu   sync.RWMutex
	byID map[vo.ID]*si.StockItem
}

func NewStockItemRepository() domain.StockItemRepository {
	return &stockItemRepository{byID: make(map[vo.ID]*si.StockItem)}
}

func (r *stockItemRepository) Save(ctx context.Context, item *si.StockItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[item.ID] = item
	return nil
}

func (r *stockItemRepository) GetByID(ctx context.Context, id vo.ID, ownerID vo.ID) (*si.StockItem, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.byID[id]
	if !ok || item.OwnerID != ownerID {
		return nil, domain.ErrStockItemNotFound
	}
	return item, nil
}
