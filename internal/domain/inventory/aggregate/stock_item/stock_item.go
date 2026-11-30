package stockitem

import (
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type StockItem struct {
	ev.BaseAggregate
	ID            vo.ID
	OwnerID       vo.ID
	Name          string
	SKU           *string
	Category      Category
	Kind          Kind
	Quantity      float64
	Unit          Unit
	MinQuantity   *float64
	UnitCost      *float64
	BatchNumber   *string
	ExpiryDate    *time.Time
	Location      *string
	SourceBillID  *vo.ID
	SourceBatchID *vo.ID
	Notes         *string
	Metadata      vo.Metadata
	CreatedAt     time.Time
	UpdatedAt     time.Time
	ArchivedAt    *time.Time
}

func New(
	ownerID vo.ID,
	name string,
	category Category,
	kind Kind,
	quantity float64,
	unit Unit,
) (*StockItem, error) {
	if ownerID.IsZero() {
		return nil, ErrOwnerRequired
	}
	if name == "" {
		return nil, ErrNameRequired
	}
	if !category.IsValid() {
		return nil, ErrInvalidCategory
	}
	if !kind.IsValid() {
		return nil, ErrInvalidKind
	}
	if quantity < 0 {
		return nil, ErrInvalidQuantity
	}
	if !unit.IsValid() {
		return nil, ErrInvalidUnit
	}
	now := time.Now()
	item := &StockItem{
		ID:        vo.NewID(),
		OwnerID:   ownerID,
		Name:      name,
		Category:  category,
		Kind:      kind,
		Quantity:  quantity,
		Unit:      unit,
		Metadata:  vo.NewMetadata(),
		CreatedAt: now,
		UpdatedAt: now,
	}
	item.AddEvent(NewStockItemCreated(item.ID))
	return item, nil
}
