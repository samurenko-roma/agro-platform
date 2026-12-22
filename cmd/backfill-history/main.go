package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samurenkoroma/agro-platform/internal/application/outbox"
	"github.com/samurenkoroma/agro-platform/internal/application/services/weather"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	loc "github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/location"
	rec "github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/record"
	weatherrepo "github.com/samurenkoroma/agro-platform/internal/domain/weather/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/postgres"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/shared/config"
	sharedrepo "github.com/samurenkoroma/agro-platform/internal/shared/repository"
	"github.com/samurenkoroma/agro-platform/pkg/db"
)

func main() {
	fromStr := flag.String("from", "2015-01-01", "start date (YYYY-MM-DD)")
	toStr := flag.String("to", "", "end date (YYYY-MM-DD), default: yesterday")
	locationID := flag.String("location", "", "optional: only this location ID")
	sleepMs := flag.Int("sleep-ms", 1000, "pause between chunks, ms")
	flag.Parse()

	log := slog.Default()

	from, err := time.Parse("2006-01-02", *fromStr)
	if err != nil {
		log.Error("invalid --from", "error", err)
		os.Exit(1)
	}

	var to time.Time
	if *toStr == "" {
		now := time.Now()
		to = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -1)
	} else {
		to, err = time.Parse("2006-01-02", *toStr)
		if err != nil {
			log.Error("invalid --to", "error", err)
			os.Exit(1)
		}
	}

	ctx := context.Background()

	cfg := config.LoadConfig()
	pool, err := db.NewPool(ctx, cfg.Db)
	if err != nil {
		log.Error("create pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	u := newUoW(pool, log)
	weatherSvc := weather.NewService(u)

	if err := run(ctx, u, weatherSvc, log, from, to, *locationID, *sleepMs); err != nil {
		log.Error("backfill failed", "error", err)
		os.Exit(1)
	}
	log.Info("backfill done")
}

func newUoW(pool *pgxpool.Pool, log *slog.Logger) uow.UnitOfWork {
	outboxFactory := func(db uow.DB) outbox.Writer {
		return postgres.NewOutboxRepo(db)
	}
	return postgres.NewUnitOfWork(pool, outboxFactory, false, log)
}

func run(
	ctx context.Context,
	u uow.UnitOfWork,
	weatherSvc *weather.Service,
	log *slog.Logger,
	from, to time.Time,
	locationID string,
	sleepMs int,
) error {
	// 1. Загружаем локации.
	locs, err := loadLocations(ctx, u, locationID)
	if err != nil {
		return err
	}
	if len(locs) == 0 {
		return errors.New("no locations found")
	}

	log.Info("backfill start",
		"locations", len(locs),
		"from", from.Format("2006-01-02"),
		"to", to.Format("2006-01-02"),
	)

	// 2. Для каждой локации — чанки по году.
	for _, l := range locs {
		if err := backfillLocation(ctx, u, weatherSvc, log, l, from, to, sleepMs); err != nil {
			return fmt.Errorf("location %s: %w", l.ID, err)
		}
	}

	return nil
}

func loadLocations(ctx context.Context, u uow.UnitOfWork, locationID string) ([]*loc.Location, error) {
	var locs []*loc.Location

	_, err := u.Execute(ctx, providers.NewWeatherProvider, func(p sharedrepo.RepositoryProvider, _ uow.Execution) (any, error) {
		wp, ok := p.(weatherrepo.WeatherProvider)
		if !ok {
			return nil, fmt.Errorf("expected WeatherProvider, got %T", p)
		}

		if locationID != "" {
			l, err := wp.Locations().GetByID(ctx, valueobject.ID(locationID))
			if err != nil {
				return nil, err
			}
			if l != nil {
				locs = []*loc.Location{l}
			}
			return nil, nil
		}

		var err error
		locs, err = wp.Locations().FindAll(ctx)
		return nil, err
	})
	return locs, err
}

func backfillLocation(
	ctx context.Context,
	u uow.UnitOfWork,
	weatherSvc *weather.Service,
	log *slog.Logger,
	l *loc.Location,
	from, to time.Time,
	sleepMs int,
) error {
	// Чанки по году: [from, from+1y), [from+1y, from+2y), ...
	cursor := from
	for cursor.Before(to) {
		chunkEnd := cursor.AddDate(1, 0, 0)
		if chunkEnd.After(to) {
			chunkEnd = to
		}

		// 1. Получить историю (без сохранения).
		records, err := weatherSvc.GetHistorical(ctx, l, cursor, chunkEnd)
		if err != nil {
			return fmt.Errorf("get historical %s..%s: %w",
				cursor.Format("2006-01-02"), chunkEnd.Format("2006-01-02"), err)
		}

		// 2. Сохранить (отдельная транзакция на чанк).
		if err := saveChunk(ctx, u, l.ID, records); err != nil {
			return fmt.Errorf("save chunk %s..%s: %w",
				cursor.Format("2006-01-02"), chunkEnd.Format("2006-01-02"), err)
		}

		log.Info("chunk done",
			"location", l.ID,
			"from", cursor.Format("2006-01-02"),
			"to", chunkEnd.Format("2006-01-02"),
			"records", len(records),
		)

		cursor = chunkEnd

		// Пауза между чанками (rate limit Open-Meteo).
		if sleepMs > 0 && cursor.Before(to) {
			time.Sleep(time.Duration(sleepMs) * time.Millisecond)
		}
	}

	return nil
}

func saveChunk(ctx context.Context, u uow.UnitOfWork, locationID valueobject.ID, records []*rec.Record) error {
	if len(records) == 0 {
		return nil
	}

	_, err := u.Execute(ctx, providers.NewWeatherProvider, func(p sharedrepo.RepositoryProvider, exec uow.Execution) (any, error) {
		wp, ok := p.(weatherrepo.WeatherProvider)
		if !ok {
			return nil, fmt.Errorf("expected WeatherProvider, got %T", p)
		}
		if err := wp.Records().SaveBatch(ctx, records); err != nil {
			return nil, err
		}
		for _, r := range records {
			exec.RegisterAggregate(r)
		}
		return nil, nil
	})
	return err
}
