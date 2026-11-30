package cultivatedvariant

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type Handler struct{ variants Projection }

func NewHandler(variants Projection) Handler {
	return Handler{variants: variants}
}

type OneQuery struct {
	ID vo.ID `json:"id" validate:"required"`
}

// GetOne
// @Summary Получить сорт/породу/штамм по ID
// @Tags catalog
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body OneQuery true "ID"
// @Success 200 {object} response.SuccessResponse{data=Detail}
// @Router /api/queries/catalog.cultivated.one_variant [post]
func (h *Handler) GetOne(ctx context.Context, query any) (any, error) {
	q, ok := query.(*OneQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	return h.variants.Get(ctx, q.ID)
}

type ListQuery struct {
	CultivatedItemID vo.ID   `json:"cultivatedItemId"`
	VariantType      *string `json:"variantType,omitempty"`
}

// GetList
// @Summary Список сортов/пород/штаммов
// @Tags catalog
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ListQuery true "ID культуры"
// @Success 200 {object} response.SuccessResponse{data=[]ListItem}
// @Router /api/queries/catalog.cultivated.list_variants [post]
func (h *Handler) GetList(ctx context.Context, query any) (any, error) {
	q, ok := query.(*ListQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	return h.variants.List(ctx, ListFilter{
		CultivatedItemID: q.CultivatedItemID,
		VariantType:      q.VariantType,
	})
}
