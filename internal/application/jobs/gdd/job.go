package gdd

import (
	"context"
	"log/slog"

	"github.com/samurenkoroma/agro-platform/internal/application/services/gdd"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	cultivation "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/cron"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	sharedrepo "github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

const lockKey = int64(2026121401)

type Job struct {
	uow    uow.UnitOfWork
	gddSvc *gdd.Service
}

func NewJob(u uow.UnitOfWork) cron.Worker {
	return &Job{uow: u, gddSvc: gdd.NewService(u)}
}

func (j *Job) Run(ctx context.Context, log *slog.Logger) {
	log.Info("gdd job: start")

	_, err := j.uow.Execute(ctx, providers.NewCultivationProvider, func(p sharedrepo.RepositoryProvider, exec uow.Execution) (any, error) {
		cp, ok := p.(cultivation.CultivationProvider)
		if !ok {
			return nil, nil
		}

		acquired, err := cp.Batches().AcquireAdvisoryXactLock(ctx, lockKey)
		if err != nil {
			return nil, err
		}
		if !acquired {
			log.Info("gdd job: lock held, skip")
			return nil, nil
		}

		statuses := []batch.BatchStatus{batch.BatchGrowing, batch.BatchFruiting, batch.BatchHarvesting}
		batches, err := cp.Batches().List(ctx, cultivation.BatchFilter{
			Statuses: statuses,
		})
		if err != nil {
			return nil, err
		}

		log.Info("gdd job: active batches", "count", len(batches))

		for _, b := range batches {
			if b.StartedAt == nil {
				continue
			}
			// TODO: координаты из Organization.location
			lat, lon := 45.92, 30.01

			res, err := j.gddSvc.Calculate(ctx, b.ID, b.OwnerID, lat, lon)
			if err != nil {
				log.Error("gdd job: calculate", "batch_id", b.ID, "error", err)
				continue
			}
			log.Debug("gdd job: processed", "batch_id", b.ID, "gdd", res.AccumulatedGDD)
		}

		return nil, nil
	})
	if err != nil {
		log.Error("gdd job: transaction failed", "error", err)
	}
}
