package cron

import (
	"context"
	"log/slog"
	"time"

	"github.com/robfig/cron/v3"
)

// Job — то, что умеет выполняться по расписанию.
type Job struct {
	Name     string // для логов
	Schedule string // cron-выражение ("15 0 * * *")
	Worker   Worker
}
type Worker interface {
	Run(ctx context.Context, log *slog.Logger)
}

type Scheduler struct {
	jobs []Job
	log  *slog.Logger
	cron *cron.Cron
	ctx  context.Context
}

func NewScheduler(log *slog.Logger) *Scheduler {
	loc, err := time.LoadLocation("Europe/Kiev")
	if err != nil {
		loc = time.Local
	}
	return &Scheduler{
		log:  log,
		cron: cron.New(cron.WithLocation(loc)),
	}
}

// Register добавляет job в список.
func (s *Scheduler) Register(j Job) {
	s.jobs = append(s.jobs, j)
}

func (s *Scheduler) Start(ctx context.Context) {
	s.ctx = ctx

	for _, j := range s.jobs {
		job := j // захватываем переменную цикла (важно!)
		_, err := s.cron.AddJob(job.Schedule, cron.FuncJob(func() {
			s.log.Info("cron job: start", "job", job.Name)
			job.Worker.Run(ctx, s.log)
			s.log.Info("cron job: done", "job", job.Name)
		}))
		if err != nil {
			s.log.Error("cron job: add", "job", job.Name, "error", err)
			continue
		}
		s.log.Info("cron job: registered", "job", job.Name, "schedule", job.Schedule)
	}

	s.cron.Start()
	s.log.Info("cron: started", "jobs", len(s.jobs))

	<-ctx.Done()
	s.log.Info("cron cron: stopping")
	s.cron.Stop()
}
