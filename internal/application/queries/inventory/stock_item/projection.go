package stockitem

import (
	"context"
	"time"

	si "github.com/samurenkoroma/agro-platform/internal/domain/inventory/aggregate/stock_item"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type Detail struct {
	ID            vo.ID      `json:"id"`
	Name          string     `json:"name"`
	SKU           *string    `json:"sku,omitempty"`
	Category      string     `json:"category"`
	Kind          string     `json:"kind"`
	Quantity      float64    `json:"quantity"`
	Unit          string     `json:"unit"`
	MinQuantity   *float64   `json:"minQuantity,omitempty"`
	UnitCost      *float64   `json:"unitCost,omitempty"`
	BatchNumber   *string    `json:"batchNumber,omitempty"`
	ExpiryDate    *time.Time `json:"expiryDate,omitempty"`
	Location      *string    `json:"location,omitempty"`
	SourceBillID  *vo.ID     `json:"sourceBillId,omitempty"`
	SourceBatchID *vo.ID     `json:"sourceBatchId,omitempty"`
	Notes         *string    `json:"notes,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
	ArchivedAt    *time.Time `json:"archivedAt,omitempty"`
}

type ListItem struct {
	ID          vo.ID      `json:"id"`
	Name        string     `json:"name"`
	SKU         *string    `json:"sku,omitempty"`
	Category    string     `json:"category"`
	Kind        string     `json:"kind"`
	Quantity    float64    `json:"quantity"`
	Unit        string     `json:"unit"`
	MinQuantity *float64   `json:"minQuantity,omitempty"`
	Location    *string    `json:"location,omitempty"`
	ExpiryDate  *time.Time `json:"expiryDate,omitempty"`
}

type ListFilter struct {
	Category *si.Category
	Kind     *si.Kind
	Search   *string
	Archived *bool
}

type Projection interface {
	Get(ctx context.Context, id, ownerID vo.ID) (*Detail, error)
	List(ctx context.Context, ownerID vo.ID, filter ListFilter) ([]ListItem, error)
}
