package bootstrap

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
	"github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/eventhandlers"
	"github.com/samurenkoroma/agro-platform/internal/application/modules"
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
}

func Build(ctx context.Context, pool *pgxpool.Pool, conf *configs.Config) (*App, error) {
	log := logger.New(conf.Logger.Level, nil)
	ctx = logger.WithContext(ctx, log)

	log.Info("bootstrap: initializing application")

	bus := inmemory.NewInMemoryEventBus()
	uow := postgres.NewUnitOfWork(pool, bus)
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
	log.Info("bootstrap: modules registered", "count", len(appModules))

	httpHandler := http2.NewRouter(http2.RouterConfig{
		CommandRouter: commandRouter,
		QueryRouter:   queryRouter,
		Uow:           uow,
		JWTService:    jwtService,
		Logger:        log,
	})
	return &App{
		DB:            pool,
		CommandRouter: commandRouter,
		QueryRouter:   queryRouter,
		HTTPHandler:   httpHandler,
	}, nil
}
