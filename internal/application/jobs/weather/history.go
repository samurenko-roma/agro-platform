package weather

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/application/services/weather"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	weatherrepo "github.com/samurenkoroma/agro-platform/internal/domain/weather/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/cron"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

const lockKey = int64(2026121401)

type Job struct {
	uow    uow.UnitOfWork
	wthSvc *weather.Service
}

func NewJob(u uow.UnitOfWork) cron.Worker {
	return &Job{uow: u, wthSvc: weather.NewService(u)}
}

func (j *Job) Run(ctx context.Context, log *slog.Logger) {
	log.Info("history sync job: start")

	_, err := j.uow.Execute(ctx, providers.NewWeatherProvider, func(p repository.RepositoryProvider, exec uow.Execution) (any, error) {
		wp, ok := p.(weatherrepo.WeatherProvider)
		if !ok {
			return nil, fmt.Errorf("expected WeatherProvider, got %T", p)
		}

		locs, err := wp.Locations().FindAll(ctx)
		if err != nil {
			return nil, fmt.Errorf("find all locations: %w", err)
		}

		now := time.Now()
		yesterday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -1)

		for _, loc := range locs {
			need, last, err := wp.Records().NeedUpdate(ctx, loc.ID, yesterday)
			if err != nil {
				return nil, fmt.Errorf("need update %s: %w", loc.ID, err)
			}
			if !need {
				continue
			}

			from := last
			if from.IsZero() {
				from = yesterday.AddDate(0, 0, -90) // 3 месяца истории
			}

			// to = yesterday + 1 day (сегодня 00:00) — включает вчера целиком
			historical, err := j.wthSvc.GetHistorical(ctx, loc, from, yesterday.AddDate(0, 0, 1))
			if err != nil {
				return nil, fmt.Errorf("get historical %s: %w", loc.ID, err)
			}

			if err := wp.Records().SaveBatch(ctx, historical); err != nil {
				return nil, fmt.Errorf("save batch %s: %w", loc.ID, err)
			}

			log.Info("history synced", "location", loc.ID, "records", len(historical))
		}

		return nil, nil
	})
	if err != nil {
		log.Error("history sync job: transaction failed", "error", err)
	}
}
