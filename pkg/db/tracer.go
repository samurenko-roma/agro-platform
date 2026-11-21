package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/samurenkoroma/agro-platform/pkg/logger"
)

type LoggingTracer struct{}

// ключи для контекста (можно вынести в отдельный тип)
type sqlKey struct{}
type argsKey struct{}
type startKey struct{}

func (t *LoggingTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	ctx = context.WithValue(ctx, sqlKey{}, data.SQL)
	ctx = context.WithValue(ctx, argsKey{}, data.Args)
	ctx = context.WithValue(ctx, startKey{}, time.Now())
	return ctx
}

func (t *LoggingTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	start, _ := ctx.Value(startKey{}).(time.Time)
	duration := time.Since(start)

	sql, _ := ctx.Value(sqlKey{}).(string)
	args, _ := ctx.Value(argsKey{}).([]any)

	log := logger.FromContext(ctx)
	log.Info("SQL",
		"sql", sql,
		"args", args,
		"duration", duration,
		"err", data.Err,
		"commandTag", data.CommandTag.String(),
	)
}
