package weather

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	weathersvc "github.com/samurenkoroma/agro-platform/internal/application/services/weather"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type getCurrentForOrgHandler struct{ svc *weathersvc.Service }

type GetCurrentForOrgQuery struct{}

func NewGetCurrentForOrg(svc *weathersvc.Service) queries.Handler {
	return &getCurrentForOrgHandler{svc: svc}
}

// Ask
// @Summary Текущая погода для организации
// @Tags weather
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse{data=Detail}
// @Router /api/queries/weather.get_current_for_org [post]
func (h *getCurrentForOrgHandler) Ask(ctx context.Context, payload any) (any, error) {
	if _, ok := payload.(*GetCurrentForOrgQuery); !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	record, err := h.svc.GetCurrentForOrganization(ctx, orgID)
	if err != nil {
		return nil, err
	}
	return toDetail(record), nil
}
