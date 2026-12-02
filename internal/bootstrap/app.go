package bootstrap

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
	"github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/modules"
	"github.com/samurenkoroma/agro-platform/internal/application/outbox"
	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	weathersvc "github.com/samurenkoroma/agro-platform/internal/application/services/weather"
	unitOfWork "github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/jwt"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/messaging/rabbitmq"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/postgres"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/weather/openmeteo"
	http2 "github.com/samurenkoroma/agro-platform/internal/interfaces/http"
	configs "github.com/samurenkoroma/agro-platform/internal/shared/config"
	"github.com/samurenkoroma/agro-platform/pkg/logger"
)

type App struct {
	DB            unitOfWork.DB
	CommandRouter commands.Router
	QueryRouter   queries.Router
	HTTPHandler   http.Handler
	Relay         *outbox.Relay
	Publisher     *rabbitmq.Publisher // ← для Close
}

func Build(ctx context.Context, pool *pgxpool.Pool, conf *configs.Config) (*App, error) {
	base := logger.FromContext(ctx)
	log := base.With("component", "bootstrap")

	apiLog := base.With("component", "api")
	outboxLog := base.With("component", "outbox")
	dbLog := base.With("component", "db")
	rmqLog := base.With("component", "rabbitmq")

	log.Info("bootstrap: initializing application")

	// RabbitMQ publisher (единственный outbox.Publisher)
	rmqPublisher, err := rabbitmq.NewPublisher(conf.RabbitMQ.URL, rmqLog)
	if err != nil {
		return nil, fmt.Errorf("rabbitmq publisher: %w", err)
	}

	// outbox factory (writer поверх tx)
	outboxFactory := func(db unitOfWork.DB) outbox.Writer {
		return postgres.NewOutboxRepo(db)
	}
	uow := postgres.NewUnitOfWork(pool, outboxFactory, dbLog)
	outboxReader := postgres.NewOutboxRepo(pool)

	jwtService := jwt.NewService(conf.Auth)
	commandRouter := commands.NewRouter()
	queryRouter := queries.NewRouter()

	provider := openmeteo.NewProvider()
	weatherSvc := weathersvc.NewService(uow, provider)
	appModules := []modules.Module{
		modules.MakeAccountModule(uow, jwtService),
		modules.MakeCatalogModule(uow, pool),
		modules.MakeSpatialModule(uow, pool),
		modules.MakeCultivationModule(uow, pool, weatherSvc),
		modules.MakeWeatherModule(weatherSvc),
		modules.MakeInventoryModule(uow, pool),
	}

	for _, module := range appModules {
		module.RegisterQueries(queryRouter)
		module.RegisterCommands(commandRouter)
	}
	// eventhandlers.RegisterBatchHandlers(bus, uow)  ← УБРАТЬ: inmemory bus больше не нужен
	log.Info("bootstrap: modules registered", "count", len(appModules))

	httpHandler := http2.NewRouter(http2.RouterConfig{
		CommandRouter: commandRouter,
		QueryRouter:   queryRouter,
		Uow:           uow,
		JWTService:    jwtService,
		Logger:        apiLog,
	})

	relay := outbox.NewRelay(outboxReader, rmqPublisher, outboxLog)

	return &App{
		DB:            pool,
		CommandRouter: commandRouter,
		QueryRouter:   queryRouter,
		HTTPHandler:   httpHandler,
		Relay:         relay,
		Publisher:     rmqPublisher, // ← для Close
	}, nil
}
