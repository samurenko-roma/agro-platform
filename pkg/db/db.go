package db

import (
	"context"
	"database/sql"

	"github.com/jackc/pgx/v5/pgxpool"
	configs "github.com/samurenkoroma/agro-platform/internal/shared/config"
)

func NewDB(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}
	return db, nil
}

func NewPool(ctx context.Context, config configs.DbConfig) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(config.Dsn)
	if err != nil {
		return nil, err
	}

	//cfg.ConnConfig.Tracer = &LoggingTracer{}

	return pgxpool.NewWithConfig(ctx, cfg)
}
