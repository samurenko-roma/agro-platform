package weather

import (
	"context"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	weathersvc "github.com/samurenkoroma/agro-platform/internal/application/services/weather"
)

type getHistoricalHandler struct{ svc *weathersvc.Service }

type GetHistoricalQuery struct {
	Latitude  float64   `json:"latitude" validate:"required"`
	Longitude float64   `json:"longitude" validate:"required"`
	From      time.Time `json:"from" validate:"required"`
	To        time.Time `json:"to" validate:"required"`
}

func NewGetHistorical(svc *weathersvc.Service) queries.Handler {
	return &getHistoricalHandler{svc: svc}
}

// Ask
// @Summary История погоды
// @Tags weather
// @Router /api/queries/weather.get_historical [post]
func (h *getHistoricalHandler) Ask(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*GetHistoricalQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	records, err := h.svc.GetHistorical(ctx, q.Latitude, q.Longitude, q.From, q.To)
	if err != nil {
		return nil, err
	}
	return toDetailList(records), nil
}
