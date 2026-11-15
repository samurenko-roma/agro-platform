package growingplan

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type listHandler struct{ plans Projection }

type ListQuery struct {
	CultivatedItemID    *vo.ID `json:"cultivatedItemId,omitempty"`
	CultivatedVariantID *vo.ID `json:"cultivatedVariantId,omitempty"`
	Archived            *bool  `json:"archived,omitempty"`
}

func NewList(plans Projection) queries.Handler {
	return &listHandler{plans: plans}
}

// Ask
// @Summary Список планов выращивания
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ListQuery false "Фильтр"
// @Success 200 {object} response.SuccessResponse{data=[]ListItem}
// @Router /api/queries/cultivation.list_growing_plans [post]
func (h *listHandler) Ask(ctx context.Context, payload any) (any, error) {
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
