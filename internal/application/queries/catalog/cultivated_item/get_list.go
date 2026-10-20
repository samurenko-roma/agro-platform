package cultivateditem

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
)

type listItemsHandler struct {
	items Projection
}

type ListQuery struct {
	Search   *string  `json:"search"`
	Category []string `json:"categories"`
	Kind     *string  `json:"kind"`
	Archived *bool    `json:"archived"`
}

func NewGetListHandler(items Projection) queries.Handler {
	return &listItemsHandler{items: items}
}

// Ask
// @Summary Список культур/грибов/животных
// @Tags catalog
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ListQuery false "Фильтр"
// @Success 200 {object} response.SuccessResponse{data=[]ListItem}
// @Router /api/queries/catalog.list_items [post]
func (h *listItemsHandler) Ask(ctx context.Context, query any) (any, error) {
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
