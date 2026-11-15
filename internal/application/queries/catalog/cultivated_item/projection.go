package cultivateditem

import (
	"context"
	"encoding/json"

	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type ListFilter struct {
	Search   *string
	Category []string
	Kind     *string
	Archived *bool
}

type Variant struct {
	ID            vo.ID   `json:"id"`
	Name          string  `json:"name"`
	VariantType   string  `json:"variantType"`
	Breeder       *string `json:"breeder"`
	DaysToHarvest *string `json:"daysToHarvest,omitempty"`
}

type Detail struct {
	ID             vo.ID           `json:"id"`
	Name           string          `json:"name"`
	LatinName      *string         `json:"latinName,omitempty"`
	Kind           string          `json:"kind"`
	Category       string          `json:"category"`
	Family         string          `json:"family"`
	GrowingProfile json.RawMessage `json:"growingProfile,omitempty"`
	Metadata       vo.Metadata     `json:"metadata"`
	Varieties      []Variant       `json:"variants"`
}

type ListItem struct {
	ID             vo.ID   `json:"id"`
	Name           string  `json:"name"`
	Kind           string  `json:"kind"`
	Category       string  `json:"category"`
	Family         string  `json:"family"`
	ImageUrl       *string `json:"imageUrl"`
	VarietiesCount uint    `json:"variantsCount"`
}

type Projection interface {
	Get(ctx context.Context, id vo.ID) (*Detail, error)
	List(ctx context.Context, filter ListFilter) ([]ListItem, error)
}
