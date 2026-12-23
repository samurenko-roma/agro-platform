package bootstrap

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
	"github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/eventhandlers"
	gddjob "github.com/samurenkoroma/agro-platform/internal/application/jobs/gdd"
	"github.com/samurenkoroma/agro-platform/internal/application/jobs/weather"
	"github.com/samurenkoroma/agro-platform/internal/application/modules"
	"github.com/samurenkoroma/agro-platform/internal/application/outbox"
	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	unitOfWork "github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/cron"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/jwt"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/messaging/rabbitmq"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/postgres"
	http2 "github.com/samurenkoroma/agro-platform/internal/interfaces/http"
	configs "github.com/samurenkoroma/agro-platform/internal/shared/config"
	"github.com/samurenkoroma/agro-platform/pkg/logger"
)

// ConsumerBinding — очередь + bind + handler'ы.
type ConsumerBinding struct {
	Consumer *rabbitmq.Consumer
	Handlers event.Handlers
}

type Job struct {
	Name     string // для логов
	Schedule string // cron-выражение ("15 0 * * *")
	Run      func(ctx context.Context)
}

type App struct {
	DB            unitOfWork.DB
	Uow           unitOfWork.UnitOfWork
	CommandRouter commands.Router
	QueryRouter   queries.Router
	HTTPHandler   http.Handler
	Relay         *outbox.Relay
	Publisher     *rabbitmq.Publisher
	Consumers     []ConsumerBinding // ← новое
	Scheduler     *cron.Scheduler
}

func Build(ctx context.Context, pool *pgxpool.Pool, conf *configs.Config) (*App, error) {
	base := logger.FromContext(ctx)
	log := base.With("component", "bootstrap")

	apiLog := base.With("component", "api")
	outboxLog := base.With("component", "outbox")
	dbLog := base.With("component", "db")

	log.Info("bootstrap: initializing application")

	rmqPublisher, err := rabbitmq.NewPublisher(conf.RabbitMQ.URL, conf.RabbitMQ.ExchangeName, base.With("component", "rabbitmq-publisher"))
	if err != nil {
		return nil, fmt.Errorf("rabbitmq publisher: %w", err)
	}

	var outboxFactory func(db unitOfWork.DB) outbox.Writer
	var relay *outbox.Relay
	var outboxReader outbox.Reader

	if conf.UseInMemory {
		outboxFactory = func(db unitOfWork.DB) outbox.Writer {
			return outbox.NewDirectWriter(rmqPublisher)
		}
	} else {
		outboxFactory = func(db unitOfWork.DB) outbox.Writer {
			return postgres.NewOutboxRepo(db)
		}
		outboxReader = postgres.NewOutboxRepo(pool)
		relay = outbox.NewRelay(outboxReader, rmqPublisher, outboxLog)
	}
	uow := postgres.NewUnitOfWork(pool, outboxFactory, conf.UseInMemory, dbLog)

	consumerCfgs := []struct {
		queue    string
		binds    []string
		handlers event.Handlers
	}{
		{
			queue:    "spatial",
			binds:    []string{"cultivation.batch.*"},
			handlers: eventhandlers.SpatialHandlers(uow),
		},
		{
			queue:    "operations",
			binds:    []string{"operations.task.*", "cultivation.batch.started"},
			handlers: eventhandlers.OperationsHandlers(uow),
		},
		// {"inventory.stock", []string{"inventory.stock.*", "cultivation.batch.harvested"}, eventhandlers.InventoryHandlers(uow)},  ← 2.3
	}

	consumers := make([]ConsumerBinding, 0, len(consumerCfgs))
	for _, cfg := range consumerCfgs {
		c, err := rabbitmq.NewConsumer(conf.RabbitMQ, cfg.queue, cfg.binds, base.With("component", "rabbitmq-consumer"))
		if err != nil {
			for _, b := range consumers {
				_ = b.Consumer.Close()
			}
			_ = rmqPublisher.Close()
			return nil, fmt.Errorf("rabbitmq consumer %s: %w", cfg.queue, err)
		}
		consumers = append(consumers, ConsumerBinding{Consumer: c, Handlers: cfg.handlers})
	}

	jwtService := jwt.NewService(conf.Auth)
	commandRouter := commands.NewRouter()
	queryRouter := queries.NewRouter()

	appModules := []modules.Module{
		modules.MakeAccountModule(uow, jwtService),
		modules.MakeCatalogModule(uow, pool),
		modules.MakeSpatialModule(uow, pool),
		modules.MakeCultivationModule(uow, pool),
		modules.MakeWeatherModule(uow),
		modules.MakeInventoryModule(uow, pool),
		modules.MakeOperationsModule(uow, pool),
	}

	for _, module := range appModules {
		module.RegisterQueries(queryRouter)
		module.RegisterCommands(commandRouter)
	}
	log.Info("bootstrap: modules registered", "count", len(appModules))

	httpHandler := http2.NewRouter(http2.RouterConfig{
		CommandRouter: commandRouter,
		QueryRouter:   queryRouter,
		Uow:           uow,
		JWTService:    jwtService,
		Logger:        apiLog,
	})

	schedulerLog := base.With("component", "scheduler")
	scheduler := cron.NewScheduler(schedulerLog)
	scheduler.Register(cron.Job{
		Name:     "gdd",
		Schedule: "45 2 * * *",
		Worker:   gddjob.NewJob(uow),
	})
	scheduler.Register(cron.Job{
		Name:     "weather sync",
		Schedule: "0 2 * * *",
		Worker:   weather.NewJob(uow),
	})

	return &App{
		DB:            pool,
		Uow:           uow,
		CommandRouter: commandRouter,
		QueryRouter:   queryRouter,
		HTTPHandler:   httpHandler,
		Relay:         relay,
		Publisher:     rmqPublisher,
		Consumers:     consumers,
		Scheduler:     scheduler,
	}, nil
}
