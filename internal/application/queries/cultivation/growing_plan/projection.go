package growingplan

import (
	"context"
	"time"

	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/growing_plan"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type Detail struct {
	ID                    vo.ID       `json:"id"`
	CultivatedItemID      vo.ID       `json:"cultivatedItemId"`
	CultivatedVariantID   *vo.ID      `json:"cultivatedVariantId,omitempty"`
	Name                  string      `json:"name"`
	Description           *string     `json:"description,omitempty"`
	Stages                []gp.Stage  `json:"stages"`
	EstimatedDurationDays *int        `json:"estimatedDurationDays,omitempty"`
	EstimatedCost         *float64    `json:"estimatedCost,omitempty"`
	Metadata              vo.Metadata `json:"metadata"`
	CreatedAt             time.Time   `json:"createdAt"`
	UpdatedAt             time.Time   `json:"updatedAt"`
	ArchivedAt            *time.Time  `json:"archivedAt,omitempty"`
}

type ListItem struct {
	ID                    vo.ID  `json:"id"`
	CultivatedItemID      vo.ID  `json:"cultivatedItemId"`
	CultivatedVariantID   *vo.ID `json:"cultivatedVariantId,omitempty"`
	Name                  string `json:"name"`
	StagesCount           int    `json:"stagesCount"`
	EstimatedDurationDays *int   `json:"estimatedDurationDays,omitempty"`
}

type ListFilter struct {
	CultivatedItemID    *vo.ID
	CultivatedVariantID *vo.ID
	Archived            *bool
}

type Projection interface {
	Get(ctx context.Context, id vo.ID, ownerID vo.ID) (*Detail, error)
	List(ctx context.Context, ownerID vo.ID, filter ListFilter) ([]ListItem, error)
}
