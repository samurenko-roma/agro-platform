package repository

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/domain/inventory/aggregate/stock_item"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type StockItemRepository interface {
	Save(ctx context.Context, item *stockitem.StockItem) error
	GetByID(ctx context.Context, id vo.ID, ownerID vo.ID) (*stockitem.StockItem, error)
	List(ctx context.Context, filter StockItemFilter) ([]*stockitem.StockItem, error)
	Archive(ctx context.Context, id vo.ID) error
}

type StockItemFilter struct {
	OwnerID  vo.ID
	Category *stockitem.Category
	Kind     *stockitem.Kind
	Search   *string
	Archived *bool
}
