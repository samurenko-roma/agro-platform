package crop

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/domain/agronomy/aggregate/crop"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type ListFilter struct {
	Search   *string
	Category []string
	Archived *bool
}

type Variety struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	DaysToHarvest int    `json:"daysToHarvest"`
}

type Detail struct {
	ID        vo.ID                `json:"id"`
	Name      string               `json:"name"`
	Category  string               `json:"category"`
	Family    string               `json:"family"`
	Agronomy  crop.AgronomyProfile `json:"agronomy"`
	Metadata  vo.Metadata          `json:"metadata"`
	Varieties []Variety            `json:"varieties"`
}
type ListItem struct {
	ID             vo.ID   `json:"id"`
	Name           string  `json:"name"`
	Category       string  `json:"category"`
	Family         string  `json:"family"`
	ImageUrl       *string `json:"imageUrl"`
	VarietiesCount uint    `json:"varietiesCount"`
}

type Projection interface {
	Get(ctx context.Context, Id string) (*Detail, error)
	List(ctx context.Context, filter ListFilter) ([]ListItem, error)
}
