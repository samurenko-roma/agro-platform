package bootstrap

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
	"github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/eventhandlers"
	"github.com/samurenkoroma/agro-platform/internal/application/modules"
	"github.com/samurenkoroma/agro-platform/internal/application/outbox"
	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	weathersvc "github.com/samurenkoroma/agro-platform/internal/application/services/weather"
	unitOfWork "github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/jwt"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/messaging/inmemory"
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
	Bus           *inmemory.InMemoryEventBus
	OutboxReader  outbox.Reader
}

func Build(ctx context.Context, pool *pgxpool.Pool, conf *configs.Config) (*App, error) {
	base := logger.FromContext(ctx) // базовый (без component)

	// Логгеры компонентов
	apiLog := base.With("component", "api")
	outboxLog := base.With("component", "outbox")
	dbLog := base.With("component", "db")

	base.Info("bootstrap: initializing application")

	bus := inmemory.NewInMemoryEventBus()
	publisher := inmemory.NewPublisher(bus)

	// outbox factory: writer поверх tx (внутри uow) или pool (для relay)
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
	eventhandlers.RegisterBatchHandlers(bus, uow)
	base.Info("bootstrap: modules registered", "count", len(appModules))

	httpHandler := http2.NewRouter(http2.RouterConfig{
		CommandRouter: commandRouter,
		QueryRouter:   queryRouter,
		Uow:           uow,
		JWTService:    jwtService,
		Logger:        apiLog,
	})

	relay := outbox.NewRelay(outboxReader, publisher, outboxLog)

	return &App{
		DB:            pool,
		CommandRouter: commandRouter,
		QueryRouter:   queryRouter,
		HTTPHandler:   httpHandler,
		Relay:         relay,
		Bus:           bus,
		OutboxReader:  outboxReader,
	}, nil
}
