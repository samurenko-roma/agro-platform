package material

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/material"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type Handler struct{ items Projection }

func NewHandler(items Projection) Handler { return Handler{items: items} }

type OneQuery struct {
	ID vo.ID `json:"id" validate:"required"`
}

// GetOne
// @Summary Получить материал каталога
// @Tags catalog
// @Router /api/queries/catalog.material.one [post]
func (h *Handler) GetOne(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*OneQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	return h.items.Get(ctx, q.ID, orgID)
}

type ListQuery struct {
	Type     *string `json:"type,omitempty"`
	Search   *string `json:"search,omitempty"`
	Archived *bool   `json:"archived,omitempty"`
}

// GetList
// @Summary Список материалов каталога
// @Tags catalog
// @Router /api/queries/catalog.materials.list [post]
func (h *Handler) GetList(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*ListQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	filter := ListFilter{Search: q.Search, Archived: q.Archived}
	if q.Type != nil {
		t := material.Type(*q.Type)
		filter.Type = &t
	}
	return h.items.List(ctx, orgID, filter)
}
