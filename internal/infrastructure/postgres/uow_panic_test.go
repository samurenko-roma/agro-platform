//go:build integration

package postgres_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samurenkoroma/agro-platform/internal/application/outbox"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	unitOfWork "github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/postgres"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
	dbtest "github.com/samurenkoroma/agro-platform/internal/testutil/postgres"
)

func TestUnitOfWork_PanicInFn_RollsBackAndPoolSurvives(t *testing.T) {
	db := dbtest.NewTestDB(t) // без modules: UoW-тесту миграции не нужны
	outboxFactory := func(db unitOfWork.DB) outbox.Writer {
		return postgres.NewOutboxRepo(db)
	}
	u := postgres.NewUnitOfWork(db.Pool, outboxFactory, slog.Default())

	// 1. Паника внутри fn — UoW должен восстановиться, откатить tx, вернуть ошибку.
	_, err := u.Execute(context.Background(),
		providers.NewCatalogProvider,
		func(_ repository.RepositoryProvider, _ uow.Execution) (any, error) {
			panic("boom")
		},
	)
	if err == nil {
		t.Fatal("expected error from panic, got nil")
	}

	// 2. Пул должен остаться рабочим: следующий Execute проходит.
	_, err = u.Execute(context.Background(),
		providers.NewCatalogProvider,
		func(_ repository.RepositoryProvider, _ uow.Execution) (any, error) {
			return "ok", nil
		},
	)
	if err != nil {
		t.Fatalf("pool not usable after panic: %v", err)
	}

	// 3. Соединения не утекли: Acquire с коротким контекстом не должен висеть.
	assertPoolNotExhausted(t, db.Pool)
}

// assertPoolNotExhausted — Acquire с коротким контекстом: если соединение
// утекло (rollback не вызван), Acquire заблокируется и вернёт ошибку.
func assertPoolNotExhausted(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("pool exhausted (leaked transaction?): %v", err)
	}
	conn.Release()
}
