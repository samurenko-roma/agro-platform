package cultivatedvariant

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type getVariantHandler struct{ variants Projection }

type OneQuery struct {
	ID vo.ID `json:"id" validate:"required"`
}

func NewGetOneHandler(variants Projection) queries.Handler {
	return &getVariantHandler{variants: variants}
}

// Ask
// @Summary Получить сорт/породу/штамм по ID
// @Tags catalog
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body OneQuery true "ID"
// @Success 200 {object} response.SuccessResponse{data=Detail}
// @Router /api/queries/catalog.get_variant [post]
func (h *getVariantHandler) Ask(ctx context.Context, query any) (any, error) {
	q, ok := query.(*OneQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	return h.variants.Get(ctx, q.ID)
}
