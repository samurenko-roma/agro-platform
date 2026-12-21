package weather

import (
	"context"
	"fmt"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	weathersvc "github.com/samurenkoroma/agro-platform/internal/application/services/weather"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	weatherrepo "github.com/samurenkoroma/agro-platform/internal/domain/weather/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
	"github.com/samurenkoroma/agro-platform/pkg/utils"
)

type Handler struct {
	svc *weathersvc.Service
	uow uow.UnitOfWork
}

func NewHandler(svc *weathersvc.Service, u uow.UnitOfWork) Handler {
	return Handler{svc: svc, uow: u}
}

type GetCurrentQuery struct {
	Latitude  float64 `json:"latitude" validate:"required"`
	Longitude float64 `json:"longitude" validate:"required"`
}

// GetCurrent
// @Summary Текущая погода в точке
// @Tags weather
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body GetCurrentQuery true "lat/lon"
// @Success 200 {object} response.SuccessResponse{data=Detail}
// @Router /api/queries/weather.current [post]
func (h *Handler) GetCurrent(ctx context.Context, payload any) (any, error) {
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

type GetCurrentForOrgQuery struct{}

// CurrentForOrg
// @Summary Текущая погода для организации
// @Tags weather
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse{data=Detail}
// @Router /api/queries/weather.current_for_org [post]
func (h *Handler) CurrentForOrg(ctx context.Context, payload any) (any, error) {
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

type GetHistoricalQuery struct {
	LocationId string     `json:"locationId" validate:"required"`
	From       utils.Date `json:"from" validate:"required"`
	To         utils.Date `json:"to" validate:"required"`
}

// GetHistorical
// @Summary История погоды
// @Tags weather
// @Router /api/queries/weather.historical [post]
func (h *Handler) GetHistorical(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*GetHistoricalQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	return h.uow.Execute(ctx, providers.NewWeatherProvider, func(p repository.RepositoryProvider, exec uow.Execution) (any, error) {
		wp, ok := p.(weatherrepo.WeatherProvider)
		if !ok {
			return nil, fmt.Errorf("expected WeatherProvider, got %T", p)
		}
		locId := vo.ID(q.LocationId)
		records, err := wp.Records().ListHistorical(ctx, weatherrepo.RecordFilter{
			LocationID: &locId,
			From:       &q.From.Time,
			To:         &q.To.Time,
		})
		if err != nil {
			return nil, err
		}

		return toDetailList(records), nil
	})
}

type GetForecastQuery struct {
	Latitude  float64 `json:"latitude" validate:"required"`
	Longitude float64 `json:"longitude" validate:"required"`
	Days      int     `json:"days" validate:"required,min=1,max=16"`
}

// GetForecast
// @Summary Прогноз погоды
// @Tags weather
// @Router /api/queries/weather.forecast [post]
func (h *Handler) GetForecast(ctx context.Context, payload any) (any, error) {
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
