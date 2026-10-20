package cultivatedvariant

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type listVariantsHandler struct{ variants Projection }

type ListQuery struct {
	CultivatedItemID vo.ID   `json:"cultivatedItemId"`
	VariantType      *string `json:"variantType,omitempty"`
}

func NewGetListHandler(variants Projection) queries.Handler {
	return &listVariantsHandler{variants: variants}
}

// Ask
// @Summary Список сортов/пород/штаммов
// @Tags catalog
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ListQuery true "ID культуры"
// @Success 200 {object} response.SuccessResponse{data=[]ListItem}
// @Router /api/queries/catalog.list_variants [post]
func (h *listVariantsHandler) Ask(ctx context.Context, query any) (any, error) {
	q, ok := query.(*ListQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	return h.variants.List(ctx, ListFilter{
		CultivatedItemID: q.CultivatedItemID,
		VariantType:      q.VariantType,
	})
}
