package stockitem

import (
	"time"

	si "github.com/samurenkoroma/agro-platform/internal/domain/inventory/aggregate/stock_item"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type CreateCommand struct {
	Name          string      `json:"name" validate:"required"`
	SKU           *string     `json:"sku,omitempty"`
	Category      si.Category `json:"category" validate:"required"`
	Kind          si.Kind     `json:"kind" validate:"required"`
	Quantity      float64     `json:"quantity"`
	Unit          si.Unit     `json:"unit" validate:"required"`
	MinQuantity   *float64    `json:"minQuantity,omitempty"`
	UnitCost      *float64    `json:"unitCost,omitempty"`
	BatchNumber   *string     `json:"batchNumber,omitempty"`
	ExpiryDate    *time.Time  `json:"expiryDate,omitempty"`
	Location      *string     `json:"location,omitempty"`
	SourceBillID  *vo.ID      `json:"sourceBillId,omitempty"`
	SourceBatchID *vo.ID      `json:"sourceBatchId,omitempty"`
	Notes         *string     `json:"notes,omitempty"`
}

type AddCommand struct {
	ID     vo.ID   `json:"id" validate:"required"`
	Amount float64 `json:"amount" validate:"required,gt=0"`
}

type WriteOffCommand struct {
	ID     vo.ID   `json:"id" validate:"required"`
	Amount float64 `json:"amount" validate:"required,gt=0"`
}

type AdjustCommand struct {
	ID          vo.ID   `json:"id" validate:"required"`
	NewQuantity float64 `json:"newQuantity" validate:"gte=0"`
}

type ArchiveCommand struct {
	ID vo.ID `json:"id" validate:"required"`
}
