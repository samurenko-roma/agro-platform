package material

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/material"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type listHandler struct{ items Projection }

type ListQuery struct {
	Type     *string `json:"type,omitempty"`
	Search   *string `json:"search,omitempty"`
	Archived *bool   `json:"archived,omitempty"`
}

func NewList(items Projection) queries.Handler { return &listHandler{items: items} }

// Ask
// @Summary Список материалов каталога
// @Tags catalog
// @Router /api/queries/catalog.materials.get_list [post]
func (h *listHandler) Ask(ctx context.Context, payload any) (any, error) {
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
