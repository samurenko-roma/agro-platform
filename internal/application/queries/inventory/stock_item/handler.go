package stockitem

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	si "github.com/samurenkoroma/agro-platform/internal/domain/inventory/aggregate/stock_item"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type Handler struct{ items Projection }

func NewHandler(items Projection) Handler { return Handler{items: items} }

type OneQuery struct {
	ID vo.ID `json:"id" validate:"required"`
}

// GetOne
// @Summary Получить
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body OneQuery true "ID"
// @Success 200 {object} response.SuccessResponse{data=Detail}
// @Router /api/queries/inventory.stock.one [post]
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
	Category *string `json:"category,omitempty"`
	Kind     *string `json:"kind,omitempty"`
	Search   *string `json:"search,omitempty"`
	Archived *bool   `json:"archived,omitempty"`
}

// GetList
// @Summary Получить
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body OneQuery true "ID"
// @Success 200 {object} response.SuccessResponse{data=[]ListItem}
// @Router /api/queries/inventory.stock.list [post]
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
