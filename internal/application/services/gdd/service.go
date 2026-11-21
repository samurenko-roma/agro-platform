package gdd

import (
	"context"
	"fmt"
	"time"

	weathersvc "github.com/samurenkoroma/agro-platform/internal/application/services/weather"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	batch "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type Result struct {
	AccumulatedGDD    float64
	TargetGDD         *float64
	BaseTemperature   float64
	ExpectedHarvestAt *time.Time
	DaysElapsed       int
}

type Service struct {
	uow     uow.UnitOfWork
	weather *weathersvc.Service
}

func NewService(u uow.UnitOfWork, w *weathersvc.Service) *Service {
	return &Service{uow: u, weather: w}
}

func (s *Service) Calculate(ctx context.Context, batchID, ownerID vo.ID, lat, lon float64) (*Result, error) {
	b, err := s.loadBatch(ctx, batchID, ownerID)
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

	// 5. Погода за [startedAt, now] — через weather.Service (кэш + провайдер).
	from := *b.StartedAt
	to := time.Now()
	records, err := s.weather.GetHistorical(ctx, lat, lon, from, to)
	if err != nil {
		return nil, fmt.Errorf("gdd: get historical weather: %w", err)
	}

	acc, days := accumulateGDD(records, baseTemp)

	result := &Result{
		AccumulatedGDD:  acc,
		TargetGDD:       targetGDD,
		BaseTemperature: baseTemp,
		DaysElapsed:     days,
	}

	if targetGDD != nil && acc < *targetGDD {
		expected, err := s.predictHarvest(ctx, lat, lon, acc, *targetGDD, baseTemp)
		if err == nil && expected != nil {
			result.ExpectedHarvestAt = expected
		}
	}

	return result, nil
}
