package gdd

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	weathersvc "github.com/samurenkoroma/agro-platform/internal/application/services/weather"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	batch "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	cultivation "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/record"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	sharedrepo "github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type Result struct {
	AccumulatedGDD    float64     `json:"accumulatedGdd"`
	TargetGDD         *float64    `json:"targetGdd"`
	BaseTemperature   float64     `json:"baseTemperature"`
	ExpectedHarvestAt *time.Time  `json:"expectedHarvestAt"`
	DaysElapsed       int         `json:"daysElapsed"`
	DailyTemperatures []DailyTemp `json:"dailyTemperatures,omitempty"` // ← новое
}
type DailyTemp struct {
	Date    string  `json:"date"`    // YYYY-MM-DD
	AvgTemp float64 `json:"avgTemp"` // среднесуточная
	Kind    string  `json:"kind"`
}
type Service struct {
	uow     uow.UnitOfWork
	weather *weathersvc.Service
}

func NewService(u uow.UnitOfWork) *Service {
	return &Service{uow: u, weather: weathersvc.NewService(u)}
}

func (s *Service) Calculate(ctx context.Context, batchID, ownerID vo.ID, lat, lon float64) (*Result, error) {
	b, err := s.loadBatch(ctx, batchID, ownerID)
	if err != nil {
		return nil, err
	}

	pu, err := s.loadProductionUnit(ctx, b.ProductionUnitID, ownerID)
	if err != nil {
		return nil, err
	}

	loc, err := s.loadLocation(ctx, *pu.LocationID)
	if err != nil {
		return nil, err
	}

	if b.StartedAt == nil || b.Status == batch.BatchPlanned {
		return &Result{AccumulatedGDD: 0, DaysElapsed: 0}, nil
	}

	it, err := s.loadItem(ctx, b.CultivatedItemID)
	if err != nil {
		return nil, err
	}
	baseTemp, err := baseTemperatureFromItem(it)
	if err != nil {
		return nil, err
	}

	var targetGDD *float64
	if b.CultivatedVariantID != nil {
		v, err := s.loadVariant(ctx, *b.CultivatedVariantID)
		if err != nil {
			return nil, err
		}
		targetGDD = targetGDDFromVariant(v)
	}

	from := *b.StartedAt
	to := time.Now()
	records, err := s.loadHistory(ctx, loc.ID, from, to)
	if err != nil {
		return nil, fmt.Errorf("gdd: get historical weather: %w", err)
	}

	acc, days := accumulateGDD(records, baseTemp)

	forecast, err := s.weather.GetForecast(ctx, lat, lon, 16)
	if err != nil {
		return nil, fmt.Errorf("gdd: get forecast weather: %w", err)
	}
	dailyTemps := buildDailyTemperatures(append(records, forecast...))

	result := &Result{
		AccumulatedGDD:    acc,
		TargetGDD:         targetGDD,
		BaseTemperature:   baseTemp,
		DaysElapsed:       days,
		DailyTemperatures: dailyTemps,
	}

	//if targetGDD != nil && acc < *targetGDD {
	//expected, err := s.predictHarvest(ctx, lat, lon, acc, *targetGDD, baseTemp)
	//if err == nil && expected != nil {
	//	result.ExpectedHarvestAt = expected
	//}
	//}

	// Сохраняем результат в Batch (кэш).
	b.UpdateGDD(acc, result.ExpectedHarvestAt)
	if err := s.saveBatch(ctx, b); err != nil {
		return nil, fmt.Errorf("gdd: save batch: %w", err)
	}

	return result, nil
}

func (s *Service) saveBatch(ctx context.Context, b *batch.Batch) error {
	_, err := s.uow.Execute(ctx, providers.NewCultivationProvider, func(p sharedrepo.RepositoryProvider, exec uow.Execution) (any, error) {
		cp, ok := p.(cultivation.CultivationProvider)
		if !ok {
			return nil, fmt.Errorf("expected CultivationProvider")
		}
		if err := cp.Batches().Save(ctx, b); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(b)
		return nil, nil
	})
	return err
}

func buildDailyTemperatures(records []*record.Record) []DailyTemp {
	// Группируем по дням (у нас уже суточные данные в DailyData)
	result := make([]DailyTemp, 0, len(records))
	for _, r := range records {
		if r.DailyData == nil || r.DailyData.TemperatureMean == nil {
			continue
		}
		result = append(result, DailyTemp{
			Date:    r.Timestamp.Format("2006-01-02"),
			AvgTemp: *r.DailyData.TemperatureMean,
			Kind:    strings.ToLower(string(r.Kind)),
		})
	}
	// Сортируем по дате (если нужно)
	sort.Slice(result, func(i, j int) bool {
		return result[i].Date < result[j].Date
	})
	return result
}
