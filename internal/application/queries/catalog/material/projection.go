package material

import (
	"context"
	"encoding/json"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/material"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type Detail struct {
	ID         vo.ID           `json:"id"`
	Type       string          `json:"type"`
	Name       string          `json:"name"`
	Brand      *string         `json:"brand,omitempty"`
	Category   *string         `json:"category,omitempty"`
	Profile    json.RawMessage `json:"profile"`
	Metadata   vo.Metadata     `json:"metadata"`
	CreatedAt  time.Time       `json:"createdAt"`
	UpdatedAt  time.Time       `json:"updatedAt"`
	ArchivedAt *time.Time      `json:"archivedAt,omitempty"`
}

type ListItem struct {
	ID       vo.ID   `json:"id"`
	Type     string  `json:"type"`
	Name     string  `json:"name"`
	Brand    *string `json:"brand,omitempty"`
	Category *string `json:"category,omitempty"`
}

type ListFilter struct {
	Type     *material.Type
	Search   *string
	Archived *bool
}

type Projection interface {
	Get(ctx context.Context, id, ownerID vo.ID) (*Detail, error)
	List(ctx context.Context, ownerID vo.ID, filter ListFilter) ([]ListItem, error)
}
