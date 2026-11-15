package growingplan

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type getOneHandler struct{ plans Projection }

type GetOneQuery struct {
	ID vo.ID `json:"id" validate:"required"`
}

func NewGetOne(plans Projection) queries.Handler {
	return &getOneHandler{plans: plans}
}

// Ask
// @Summary Получить план выращивания
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body GetOneQuery true "ID"
// @Success 200 {object} response.SuccessResponse{data=Detail}
// @Router /api/queries/cultivation.get_growing_plan [post]
func (h *getOneHandler) Ask(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*GetOneQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	return h.plans.Get(ctx, q.ID, orgID)
}
