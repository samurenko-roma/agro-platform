package stockitem

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	si "github.com/samurenkoroma/agro-platform/internal/domain/inventory/aggregate/stock_item"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type listHandler struct{ items Projection }

type ListQuery struct {
	Category *string `json:"category,omitempty"`
	Kind     *string `json:"kind,omitempty"`
	Search   *string `json:"search,omitempty"`
	Archived *bool   `json:"archived,omitempty"`
}

func NewList(items Projection) queries.Handler { return &listHandler{items: items} }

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
	if q.Category != nil {
		c := si.Category(*q.Category)
		filter.Category = &c
	}
	if q.Kind != nil {
		k := si.Kind(*q.Kind)
		filter.Kind = &k
	}
	return h.items.List(ctx, orgID, filter)
}
