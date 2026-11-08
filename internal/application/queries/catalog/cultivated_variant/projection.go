package cultivatedvariant

import (
	"context"
	"encoding/json"

	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type ListFilter struct {
	CultivatedItemID vo.ID
	VariantType      *string
}

type Detail struct {
	ID               vo.ID           `json:"id"`
	CultivatedItemID vo.ID           `json:"cultivatedItemId"`
	Name             string          `json:"name"`
	VariantType      string          `json:"variantType"`
	Breeder          *string         `json:"breeder,omitempty"`
	VariantProfile   json.RawMessage `json:"variantProfile,omitempty"`
	Metadata         vo.Metadata     `json:"metadata"`
}

type ListItem struct {
	ID               vo.ID  `json:"id"`
	CultivatedItemID vo.ID  `json:"cultivatedItemId"`
	ItemName         string `json:"itemName"`
	Name             string `json:"name"`
	VariantType      string `json:"variantType"`
	DaysToHarvest    *int   `json:"daysToHarvest,omitempty"`
}

type Projection interface {
	Get(ctx context.Context, id vo.ID) (*Detail, error)
	List(ctx context.Context, filter ListFilter) ([]ListItem, error)
}
