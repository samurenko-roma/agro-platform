package cultivateditem

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type getItemHandler struct{ items Projection }

type OneQuery struct {
	ID vo.ID `json:"id" validate:"required"`
}

func NewGetOneHandler(items Projection) queries.Handler {
	return &getItemHandler{items: items}
}

// Ask
// @Summary Получить культуру по ID
// @Tags catalog
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body OneQuery true "ID"
// @Success 200 {object} response.SuccessResponse{data=Detail}
// @Router /api/queries/catalog.get_item [post]
func (h *getItemHandler) Ask(ctx context.Context, query any) (any, error) {
	q, ok := query.(*OneQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	return h.items.Get(ctx, q.ID)
}
