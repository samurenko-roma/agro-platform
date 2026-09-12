package growingcycle

import (
	"context"
	"errors"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type listHandler struct {
	cycles Projection
}

func NewList(cycles Projection) queries.Handler {
	return &listHandler{
		cycles: cycles,
	}
}

type ListQuery struct {
	UnitId *string `json:"unitId,omitempty"`
}

// Ask godoc
// @Summary Список посевов
// @Description Список посевов
// @Tags production
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ListQuery false "Фильтр по unit"
// @Success 200 {object} response.SuccessResponse{data=[]ListItem}
// @Router /api/queries/production.list_growing_cycles [post]
func (h *listHandler) Ask(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*ListQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, ok := ctx.Value("organization_id").(string)
	if !ok {
		return nil, errors.New("organization_id is required")
	}
	return h.cycles.List(ctx, FilterCycle{
		OwnerId: vo.ID(orgID),
		UnitId:  cmd.UnitId,
	})
}
