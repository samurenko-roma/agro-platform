//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/postgres"
	dbtest "github.com/samurenkoroma/agro-platform/internal/testutil/postgres"
)

func TestOutbox_AppendFetchMark(t *testing.T) {
	db := dbtest.NewTestDB(t, "system")
	repo := postgres.NewOutboxRepo(db.Pool)
	ctx := context.Background()

	// batch.Started — указатель (после твоей правки events.go)
	started := batch.NewStarted(vo.NewID(), vo.NewID(), vo.NewID(), []batch.Stage{})
	if err := repo.Append(ctx, []event.DomainEvent{started}); err != nil {
		t.Fatalf("append: %v", err)
	}

	msgs, err := repo.FetchPending(ctx, 10)
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if len(msgs) != 1 {
		t.Fatalf("expected 1 message, got %d", len(msgs))
	}
	if msgs[0].EventType != batch.EventStarted {
		t.Errorf("event type: got %s", msgs[0].EventType)
	}

	// десериализация через registry
	e, ok := event.NewFromType(msgs[0].EventType)
	if !ok {
		t.Fatalf("event type not registered: %s", msgs[0].EventType)
	}
	if err := json.Unmarshal(msgs[0].Payload, e); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if err := repo.MarkProcessed(ctx, msgs[0].ID); err != nil {
		t.Fatalf("mark processed: %v", err)
	}

	// повторный Fetch — пусто
	msgs, err = repo.FetchPending(ctx, 10)
	if err != nil {
		t.Fatalf("fetch after processed: %v", err)
	}
	if len(msgs) != 0 {
		t.Errorf("expected 0 after processed, got %d", len(msgs))
	}
}
