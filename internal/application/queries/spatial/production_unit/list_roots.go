package productionunit

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type listRootsHandler struct {
	units Projection
}

func NewListRoots(units Projection) queries.Handler {
	return &listRootsHandler{
		units: units,
	}
}

type ListRootsQuery struct {
	Id string `json:"id,omitempty"`
}

// @Summary Список корневых узлов организации (с вложенными деревьями)
// @Tags spatial
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse{data=[]productionunit.DTO}
// @Router /api/queries/spatial.list_production_units [post]
func (h *listRootsHandler) Ask(ctx context.Context, payload any) (any, error) {
	_, ok := payload.(*ListRootsQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, ok := ctxkeys.FromContext(ctx, ctxkeys.OrganizationID)
	if !ok {
		return nil, queries.ErrMissingOrganizationID
	}
	return h.units.ListRoots(ctx, vo.ID(orgID))
}
