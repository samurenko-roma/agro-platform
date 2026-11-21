package weather

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	weathersvc "github.com/samurenkoroma/agro-platform/internal/application/services/weather"
)

type getCurrentHandler struct{ svc *weathersvc.Service }

type GetCurrentQuery struct {
	Latitude  float64 `json:"latitude" validate:"required"`
	Longitude float64 `json:"longitude" validate:"required"`
}

func NewGetCurrent(svc *weathersvc.Service) queries.Handler {
	return &getCurrentHandler{svc: svc}
}

// Ask
// @Summary Текущая погода в точке
// @Tags weather
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body GetCurrentQuery true "lat/lon"
// @Success 200 {object} response.SuccessResponse{data=Detail}
// @Router /api/queries/weather.get_current [post]
func (h *getCurrentHandler) Ask(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*GetCurrentQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	record, err := h.svc.GetCurrent(ctx, q.Latitude, q.Longitude)
	if err != nil {
		return nil, err
	}
	return toDetail(record), nil
}
