// Package swaggerdocs содержит "теневые" (никогда не вызываемые) функции
// с swag-аннотациями — источник для генерации docs/swagger/openapi.json.
//
// У каждой CQRS-команды/запроса — свой задокументированный путь вида
// /api/commands/{name} или /api/queries/{name}. Эти пути РЕАЛЬНЫ (см.
// CommandByNameEndpoint/QueryByNameEndpoint в internal/interfaces/http) —
// тело запроса в них это сразу "data", без конверта. Классический вызов
// через POST /api/commands с конвертом {"command"/"query", "data"}
// продолжает работать параллельно — это просто два способа обратиться к
// одному и тому же диспатчеру.
//
// ВАЖНО: @BasePath намеренно пустой (не "/api"), потому что /auth/* живут
// на корне (см. router.go), а не под /api — префикс "/api" прописан явно
// в @Router каждой команды/запроса.
//package swaggerdocs

// @title Agro Platform API
// @version 1.0
// @description CQRS-style API. У каждой команды/запроса — свой путь вида
// @description /api/commands/{name} или /api/queries/{name}, тело = data.
// @host api.lab.note
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description JWT из POST /auth/login. Формат: "Bearer <token>"
// func GeneralInfo() {}

package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/bootstrap"
	configs "github.com/samurenkoroma/agro-platform/internal/shared/config"
	"github.com/samurenkoroma/agro-platform/pkg/db"
	"github.com/samurenkoroma/agro-platform/pkg/logger"
)

func main() {
	conf := configs.LoadConfig()
	if err := conf.Validate(); err != nil {
		log.Fatalf("config: %v", err)
	}
	baseLogger := logger.New(conf.Logger.Level, nil)
	slog.SetDefault(baseLogger)
	ctx, cancel := context.WithCancel(logger.WithContext(context.Background(), baseLogger))
	defer cancel()

	pool, err := db.NewPool(ctx, conf.Db)
	if err != nil {
		baseLogger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	baseLogger.Info("database connected")

	app, err := bootstrap.Build(ctx, pool, conf)
	if err != nil {
		baseLogger.Error("failed to build app", "error", err)
		os.Exit(1)
	}

	go app.Relay.Run(ctx)
	baseLogger.Info("outbox relay started")

	addr := conf.Server.ApiPort
	srv := &http.Server{
		Addr:         addr,
		Handler:      app.HTTPHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		baseLogger.Info("server started", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			baseLogger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-quit
	baseLogger.Info("shutting down...")
	cancel()

	shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		baseLogger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}

	baseLogger.Info("server stopped")
}
