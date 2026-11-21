package weather

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	weathersvc "github.com/samurenkoroma/agro-platform/internal/application/services/weather"
)

type getForecastHandler struct{ svc *weathersvc.Service }

type GetForecastQuery struct {
	Latitude  float64 `json:"latitude" validate:"required"`
	Longitude float64 `json:"longitude" validate:"required"`
	Days      int     `json:"days" validate:"required,min=1,max=16"`
}

func NewGetForecast(svc *weathersvc.Service) queries.Handler {
	return &getForecastHandler{svc: svc}
}

// Ask
// @Summary Прогноз погоды
// @Tags weather
// @Router /api/queries/weather.get_forecast [post]
func (h *getForecastHandler) Ask(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*GetForecastQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	records, err := h.svc.GetForecast(ctx, q.Latitude, q.Longitude, q.Days)
	if err != nil {
		return nil, err
	}
	return toDetailList(records), nil
}
