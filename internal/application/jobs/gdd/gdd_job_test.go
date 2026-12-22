//go:build integration

package gdd_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	gddjob "github.com/samurenkoroma/agro-platform/internal/application/jobs/gdd"
	"github.com/samurenkoroma/agro-platform/internal/application/outbox"
	"github.com/samurenkoroma/agro-platform/internal/application/services/gdd"
	"github.com/samurenkoroma/agro-platform/internal/application/services/weather"
	unitOfWork "github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	cultivation "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	rec "github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/record"
	weatherprovider "github.com/samurenkoroma/agro-platform/internal/domain/weather/provider"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/postgres"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	sharedrepo "github.com/samurenkoroma/agro-platform/internal/shared/repository"
	dbtest "github.com/samurenkoroma/agro-platform/internal/testutil/postgres"
)

func ptr[T any](v T) *T { return &v }
func TestGDDJob_Run(t *testing.T) {
	db := dbtest.NewTestDB(t, "iam", "catalog", "spatial", "cultivation", "weather")
	ctx := context.Background()

	outboxFactory := func(db unitOfWork.DB) outbox.Writer {
		return postgres.NewOutboxRepo(db)
	}
	u := postgres.NewUnitOfWork(db.Pool, outboxFactory, true, slog.Default())

	now := time.Now()
	historical := []weatherprovider.HistoricalPoint{
		{Time: now.AddDate(0, 0, -5), Data: rec.DailyWeatherData{TemperatureMean: ptr(20.0)}},
		{Time: now.AddDate(0, 0, -4), Data: rec.DailyWeatherData{TemperatureMean: ptr(22.0)}},
		{Time: now.AddDate(0, 0, -3), Data: rec.DailyWeatherData{TemperatureMean: ptr(18.0)}},
		{Time: now.AddDate(0, 0, -2), Data: rec.DailyWeatherData{TemperatureMean: ptr(25.0)}},
		{Time: now.AddDate(0, 0, -1), Data: rec.DailyWeatherData{TemperatureMean: ptr(20.0)}},
	}
	mockProvider := &mockWeatherProvider{historical: historical}

	weatherSvc := weather.NewService(u, mockProvider)
	gddSvc := gdd.NewService(u, weatherSvc)

	ownerID := dbtest.CreateTestOrganization(t, db, ctx)
	itemID := dbtest.CreateTestCultivatedItem(t, db, ctx)
	unitID := dbtest.CreateTestProductionUnit(t, db, ctx, ownerID)
	batchID := dbtest.CreateTestBatch(t, db, ctx, ownerID, unitID, itemID, now.AddDate(0, 0, -5))

	job := gddjob.NewJob(u, gddSvc, slog.Default())
	job.Run(ctx)

	var b *batch.Batch
	_, err := u.Execute(ctx, providers.NewCultivationProvider, func(p sharedrepo.RepositoryProvider, _ unitOfWork.Execution) (any, error) {
		cp, ok := p.(cultivation.CultivationProvider)
		if !ok {
			return nil, nil
		}
		var err error
		b, err = cp.Batches().GetByID(ctx, batchID, ownerID)
		return nil, err
	})
	if err != nil {
		t.Fatalf("get batch: %v", err)
	}
	if b == nil {
		t.Fatal("batch not found")
	}
	if b.AccumulatedGDD == nil {
		t.Fatal("AccumulatedGDD not set")
	}
	wantGDD := 80.0
	if *b.AccumulatedGDD != wantGDD {
		t.Errorf("AccumulatedGDD: got %v, want %v", *b.AccumulatedGDD, wantGDD)
	}
	if b.LastGDDCalcAt == nil {
		t.Error("LastGDDCalcAt not set")
	}
}
