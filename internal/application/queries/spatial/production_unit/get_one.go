package productionunit

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	_ "github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type Handler struct {
	units Projection
}

func NewHandler(units Projection) Handler {
	return Handler{units: units}
}

type OneQuery struct {
	Id string `json:"id" validate:"required"`
}

// GetOne docGetProductionUnit godoc
// @Summary Получить узел вместе с поддеревом
// @Tags spatial
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body GetOneQuery true "ID узла"
// @Success 200 {object} response.SuccessResponse{data=DTO}
// @Router /api/queries/spatial.pu.one [post]
func (h *Handler) GetOne(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*OneQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	return h.units.Get(ctx, vo.ID(q.Id), orgID)
}

type ListRootsQuery struct {
	Id string `json:"id,omitempty"`
}

// GetList docGetProductionUnits godoc
// @Summary Список корневых узлов организации (с вложенными деревьями)
// @Tags spatial
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse{data=[]productionunit.DTO}
// @Router /api/queries/spatial.pu.list [post]
func (h *Handler) GetList(ctx context.Context, payload any) (any, error) {
	_, ok := payload.(*ListRootsQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	return h.units.ListRoots(ctx, orgID)
}
