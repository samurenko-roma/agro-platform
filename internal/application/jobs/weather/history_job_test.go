//go:build integration

package weather_test

import (
	"context"
	"log/slog"
	"testing"

	weatherjob "github.com/samurenkoroma/agro-platform/internal/application/jobs/weather"
	"github.com/samurenkoroma/agro-platform/internal/application/outbox"
	unitOfWork "github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/postgres"
	dbtest "github.com/samurenkoroma/agro-platform/internal/testutil/postgres"
)

func TestWeatherHistorySyncJob_Run(t *testing.T) {
	db := dbtest.NewTestDB(t, "iam", "catalog", "spatial", "weather")
	ctx := context.Background()

	outboxFactory := func(db unitOfWork.DB) outbox.Writer {
		return postgres.NewOutboxRepo(db)
	}
	u := postgres.NewUnitOfWork(db.Pool, outboxFactory, false, slog.Default())

	dbtest.CreateTestLocation(t, db, ctx)
	//itemID := dbtest.CreateTestCultivatedItem(t, db, ctx)
	//unitID := dbtest.CreateTestProductionUnit(t, db, ctx, ownerID)
	//batchID := dbtest.CreateTestBatch(t, db, ctx, ownerID, unitID, itemID, now.AddDate(0, 0, -5))

	job := weatherjob.NewJob(u)
	job.Run(ctx, slog.Default())

}
