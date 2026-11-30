package growingplan

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type Handler struct{ plans Projection }

func NewHandler(plans Projection) Handler {
	return Handler{plans: plans}
}

type OneQuery struct {
	ID vo.ID `json:"id" validate:"required"`
}

// GetOne
// @Summary Получить план выращивания
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body GetOneQuery true "ID"
// @Success 200 {object} response.SuccessResponse{data=Detail}
// @Router /api/queries/cultivation.growing_plan.one [post]
func (h *Handler) GetOne(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*OneQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	return h.plans.Get(ctx, q.ID, orgID)
}

type ListQuery struct {
	CultivatedItemID    *vo.ID `json:"cultivatedItemId,omitempty"`
	CultivatedVariantID *vo.ID `json:"cultivatedVariantId,omitempty"`
	Archived            *bool  `json:"archived,omitempty"`
}

// GetList
// @Summary Список планов выращивания
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ListQuery false "Фильтр"
// @Success 200 {object} response.SuccessResponse{data=[]ListItem}
// @Router /api/queries/cultivation.growing_plan.list [post]
func (h *Handler) GetList(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*ListQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	return h.plans.List(ctx, orgID, ListFilter{
		CultivatedItemID:    q.CultivatedItemID,
		CultivatedVariantID: q.CultivatedVariantID,
		Archived:            q.Archived,
	})
}
