package weather

import (
	"context"
	"fmt"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/location"
	rec "github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/record"
	"github.com/samurenkoroma/agro-platform/internal/domain/weather/provider"
	weatherrepo "github.com/samurenkoroma/agro-platform/internal/domain/weather/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/weather/openmeteo"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
	"github.com/samurenkoroma/agro-platform/pkg/logger"
)

// CacheTTL — сколько считаем данные «свежими».
const (
	CurrentTTL  = 1 * time.Hour
	ForecastTTL = 1 * time.Hour
)

type Service struct {
	uow      uow.UnitOfWork
	provider provider.WeatherProvider
}

func NewService(u uow.UnitOfWork) *Service {
	return &Service{uow: u, provider: openmeteo.NewProvider()}
}

// GetCurrent — текущая погода в точке (lat, lon).
// Сначала кэш (CURRENT за последний час), иначе — запрос к провайдеру + сохранение.
func (s *Service) GetCurrent(ctx context.Context, lat, lon float64) (*rec.Record, error) {
	log := logger.FromContext(ctx)

	var result *rec.Record
	_, err := s.uow.Execute(ctx, providers.NewWeatherProvider, func(p repository.RepositoryProvider, exec uow.Execution) (any, error) {
		wp, ok := p.(weatherrepo.WeatherProvider)
		if !ok {
			return nil, fmt.Errorf("expected WeatherProvider, got %T", p)
		}

		loc, err := wp.Locations().FindOrCreateCell(ctx, lat, lon)
		if err != nil {
			return nil, fmt.Errorf("find or create cell: %w", err)
		}

		// Запрос к провайдеру.
		data, err := s.provider.FetchCurrent(ctx, lat, lon)
		if err != nil {
			return nil, fmt.Errorf("fetch current: %w", err)
		}
		record := rec.NewCurrent(loc.ID, s.provider.Name(), *data)
		if err := wp.Records().Save(ctx, record); err != nil {
			return nil, fmt.Errorf("save current: %w", err)
		}
		exec.RegisterAggregate(record)
		result = record
		log.Info("weather: synced current", "lat", lat, "lon", lon, "source", s.provider.Name())
		return nil, nil
	})
	return result, err
}

// GetForecast — прогноз на days дней (почасовой). Кэш — 1 час.
func (s *Service) GetForecast(ctx context.Context, lat, lon float64, days int) ([]*rec.Record, error) {
	if days < 1 || days > 16 {
		days = 7
	}

	var result []*rec.Record
	_, err := s.uow.Execute(ctx, providers.NewWeatherProvider, func(p repository.RepositoryProvider, exec uow.Execution) (any, error) {
		wp, ok := p.(weatherrepo.WeatherProvider)
		if !ok {
			return nil, fmt.Errorf("expected WeatherProvider, got %T", p)
		}
		loc, err := wp.Locations().FindOrCreateCell(ctx, lat, lon)
		if err != nil {
			return nil, err
		}

		// Запрос к провайдеру.
		points, err := s.provider.FetchForecast(ctx, lat, lon, days)
		if err != nil {
			return nil, fmt.Errorf("fetch forecast: %w", err)
		}
		for _, pt := range points {
			result = append(result, rec.NewForecastDaily(loc.ID, s.provider.Name(), pt.Time, pt.DailyData))
		}

		return nil, nil
	})
	return result, err
}

// GetHistorical — запрашивает исторические данные у провайдера (без сохранения).
// Принимает доменную локацию (уже с ID и координатами).
// Сохранение — ответственность вызывающего (крон).
func (s *Service) GetHistorical(ctx context.Context, location *location.Location, from, to time.Time) ([]*rec.Record, error) {
	if location == nil {
		return nil, fmt.Errorf("location is nil")
	}

	lat, lon, err := location.CellCoords()
	if err != nil {
		return nil, fmt.Errorf("location cell coords: %w", err)
	}

	points, err := s.provider.FetchHistorical(ctx, lat, lon, from, to)
	if err != nil {
		return nil, fmt.Errorf("fetch historical: %w", err)
	}

	records := make([]*rec.Record, 0, len(points))
	for _, pt := range points {
		records = append(records, rec.NewHistoricalDaily(location.ID, s.provider.Name(), pt.Time, pt.Data))
	}
	return records, nil
}
