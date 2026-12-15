package weather

import (
	"context"
	"fmt"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/organization"
	iamrepo "github.com/samurenkoroma/agro-platform/internal/domain/account/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	rec "github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/record"
	"github.com/samurenkoroma/agro-platform/internal/domain/weather/provider"
	weatherrepo "github.com/samurenkoroma/agro-platform/internal/domain/weather/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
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

func NewService(u uow.UnitOfWork, p provider.WeatherProvider) *Service {
	return &Service{uow: u, provider: p}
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

		// Кэш: CURRENT за последний час.
		latest, err := wp.Records().GetLatestCurrent(ctx, loc.ID)
		if err != nil {
			return nil, err
		}
		if latest != nil && time.Since(latest.Timestamp) < CurrentTTL {
			result = latest
			return nil, nil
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

		//now := time.Now()
		//cached, err := wp.Records().ListForecast(ctx, loc.ID, now)
		//if err != nil {
		//	return nil, err
		//}
		//// Если есть прогноз на ближайшие сутки — считаем свежим.
		//if len(cached) > 0 {
		//	// «Свежесть» — по forecast_at самой свежей записи.
		//	freshest := cached[0].ForecastAt
		//	for _, r := range cached {
		//		if r.ForecastAt != nil && (freshest == nil || r.ForecastAt.After(*freshest)) {
		//			freshest = r.ForecastAt
		//		}
		//	}
		//	if freshest != nil && time.Since(*freshest) < ForecastTTL {
		//		result = cached
		//		return nil, nil
		//	}
		//}

		// Запрос к провайдеру.
		points, err := s.provider.FetchForecast(ctx, lat, lon, days)
		if err != nil {
			return nil, fmt.Errorf("fetch forecast: %w", err)
		}
		records := make([]*rec.Record, 0, len(points))
		for _, pt := range points {
			records = append(records, rec.NewForecastDaily(loc.ID, s.provider.Name(), pt.Time, pt.DailyData))
		}
		//if err := wp.Records().SaveBatch(ctx, records); err != nil {
		//	return nil, err
		//}
		for _, r := range records {
			exec.RegisterAggregate(r)
		}
		result = records
		return nil, nil
	})
	return result, err
}

// GetHistorical — исторические данные за период. Кэш — не кэшируем (запрос по требованию).
func (s *Service) GetHistorical(ctx context.Context, lat, lon float64, from, to time.Time) ([]*rec.Record, error) {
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

		// Кэш: HISTORICAL за период.
		cached, err := wp.Records().ListHistorical(ctx, weatherrepo.RecordFilter{
			LocationID: &loc.ID,
			Kind:       ptrKind(rec.KindHistorical),
			From:       &from,
			To:         &to,
		})
		if err != nil {
			return nil, err
		}
		if len(cached) > 0 {
			result = cached
			return nil, nil
		}

		points, err := s.provider.FetchHistorical(ctx, lat, lon, from, to)
		if err != nil {
			return nil, fmt.Errorf("fetch historical: %w", err)
		}
		records := make([]*rec.Record, 0, len(points))
		for _, pt := range points {
			records = append(records, rec.NewHistoricalDaily(loc.ID, s.provider.Name(), pt.Time, pt.Data))
		}
		if err := wp.Records().SaveBatch(ctx, records); err != nil {
			return nil, err
		}
		for _, r := range records {
			exec.RegisterAggregate(r)
		}
		result = records
		return nil, nil
	})
	return result, err
}

func ptrKind(k rec.Kind) *rec.Kind { return &k }

// GetCurrentForOrganization — текущая погода для организации.
// Берёт location из iam.organizations (Point), snap → cell → weather.
func (s *Service) GetCurrentForOrganization(ctx context.Context, orgID vo.ID) (*rec.Record, error) {
	// 1. Загрузить Organization (location).
	org, err := s.loadOrganization(ctx, orgID)
	if err != nil {
		return nil, err
	}
	if org.Location == nil {
		return nil, fmt.Errorf("organization %s has no location", orgID)
	}
	lat, lon, err := org.Location.PointCoords()
	if err != nil {
		return nil, err
	}
	// 2. GetCurrent (snap → cell → кэш/провайдер).
	return s.GetCurrent(ctx, lat, lon)
}

func (s *Service) GetForecastForOrganization(ctx context.Context, orgID vo.ID, days int) ([]*rec.Record, error) {
	org, err := s.loadOrganization(ctx, orgID)
	if err != nil {
		return nil, err
	}
	if org.Location == nil {
		return nil, fmt.Errorf("organization %s has no location", orgID)
	}
	lat, lon, err := org.Location.PointCoords()
	if err != nil {
		return nil, err
	}
	return s.GetForecast(ctx, lat, lon, days)
}

func (s *Service) loadOrganization(ctx context.Context, orgID vo.ID) (*organization.Organization, error) {
	var org *organization.Organization
	_, err := s.uow.Execute(ctx, providers.NewAccountProvider, func(p repository.RepositoryProvider, _ uow.Execution) (any, error) {
		ap, ok := p.(iamrepo.AccountProvider)
		if !ok {
			return nil, fmt.Errorf("expected AccountProvider")
		}
		var err error
		org, err = ap.Organizations().FindByID(ctx, string(orgID))
		return nil, err
	})
	return org, err
}
