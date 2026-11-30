package cultivateditem

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type Handler struct{ items Projection }

type OneQuery struct {
	ID vo.ID `json:"id" validate:"required"`
}

func NewHandler(items Projection) Handler {
	return Handler{items: items}
}

// GetOne
// @Summary Получить культуру по ID
// @Tags catalog
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body OneQuery true "ID"
// @Success 200 {object} response.SuccessResponse{data=Detail}
// @Router /api/queries/catalog.cultivated.one_item [post]
func (h *Handler) GetOne(ctx context.Context, query any) (any, error) {
	q, ok := query.(*OneQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	return h.items.Get(ctx, q.ID)
}

type ListQuery struct {
	Search   *string  `json:"search"`
	Category []string `json:"categories"`
	Kind     *string  `json:"kind"`
	Archived *bool    `json:"archived"`
}

// GetList
// @Summary Список культур/грибов/животных
// @Tags catalog
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ListQuery false "Фильтр"
// @Success 200 {object} response.SuccessResponse{data=[]ListItem}
// @Router /api/queries/catalog.cultivated.list_items [post]
func (h *Handler) GetList(ctx context.Context, query any) (any, error) {
	q, ok := query.(*ListQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	return h.items.List(ctx, ListFilter{
		Search:   q.Search,
		Category: q.Category,
		Kind:     q.Kind,
		Archived: q.Archived,
	})
}
