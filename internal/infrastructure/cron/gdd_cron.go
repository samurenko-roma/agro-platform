package cron

import (
	"context"
	"log/slog"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/samurenkoroma/agro-platform/internal/application/services/gdd"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	batch "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	cultivation "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	sharedrepo "github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

const gddLockKey = int64(2026121401)

type GDDScheduler struct {
	uow    uow.UnitOfWork
	gddSvc *gdd.Service
	log    *slog.Logger
	cron   *cron.Cron
}

func NewGDDScheduler(u uow.UnitOfWork, svc *gdd.Service, log *slog.Logger) *GDDScheduler {
	// Загружаем зону Киева (или time.Local, если сервер в нужной зоне)
	loc, err := time.LoadLocation("Europe/Kiev")
	if err != nil {
		loc = time.Local
	}

	return &GDDScheduler{
		uow:    u,
		gddSvc: svc,
		log:    log,
		// WithLocation — все расписания интерпретируются в этой зоне [citation:6]
		cron: cron.New(cron.WithLocation(loc)),
	}
}

func (s *GDDScheduler) Start(ctx context.Context) {
	// "15 0 * * *" = каждый день в 00:15 (5 полей: мин час день месяц день_недели)
	// [citation:4][citation:6]
	_, err := s.cron.AddFunc("15 0 * * *", func() {
		s.run(ctx)
	})
	if err != nil {
		s.log.Error("gdd cron: add func", "error", err)
		return
	}

	s.cron.Start()
	s.log.Info("gdd cron: started (daily 00:15 Europe/Kiev)")

	// Ждём отмены контекста
	<-ctx.Done()
	s.cron.Stop()
}

func (s *GDDScheduler) RunOnce(ctx context.Context) {
	s.run(ctx)
}

func (s *GDDScheduler) run(ctx context.Context) {
	s.log.Info("gdd cron: start")

	_, err := s.uow.Execute(ctx, providers.NewCultivationProvider, func(p sharedrepo.RepositoryProvider, exec uow.Execution) (any, error) {
		cp, ok := p.(cultivation.CultivationProvider)
		if !ok {
			return nil, nil
		}

		// Advisory xact lock — снимется при коммите [citation:4]
		acquired, err := cp.Batches().AcquireAdvisoryXactLock(ctx, gddLockKey)
		if err != nil {
			return nil, err
		}
		if !acquired {
			s.log.Info("gdd cron: lock held, skip")
			return nil, nil
		}

		statuses := []batch.BatchStatus{batch.BatchGrowing, batch.BatchFruiting, batch.BatchHarvesting}
		batches, err := cp.Batches().List(ctx, cultivation.BatchFilter{
			Statuses: statuses,
		})
		if err != nil {
			return nil, err
		}

		s.log.Info("gdd cron: active batches", "count", len(batches))

		for _, b := range batches {
			if b.StartedAt == nil {
				continue
			}
			if b.OwnerID.IsZero() {
				s.log.Warn("gdd cron: batch has empty owner_id", "batch_id", b.ID)
				continue
			}
			// TODO: координаты из Organization.location
			lat, lon := 45.92, 30.01

			res, err := s.gddSvc.Calculate(ctx, b.ID, b.OwnerID, lat, lon)
			if err != nil {
				s.log.Error("gdd cron: calculate", "batch_id", b.ID, "error", err)
				continue
			}
			s.log.Debug("gdd cron: processed", "batch_id", b.ID, "gdd", res.AccumulatedGDD)
		}

		return nil, nil
	})
	if err != nil {
		s.log.Error("gdd cron: transaction failed", "error", err)
	}
}
