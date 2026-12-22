//go:build integration

package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	configs "github.com/samurenkoroma/agro-platform/internal/shared/config"
	"github.com/samurenkoroma/agro-platform/pkg/db"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

type TestDB struct {
	Pool *pgxpool.Pool
	DSN  string
}

// migrationsRoot — относительный путь от этого файла до папки migrations.
var migrationsRoot = func() string {
	_, file, _, _ := runtime.Caller(0) // путь к container.go
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "migrations")
}()

func NewTestDB(t *testing.T, modules ...string) *TestDB {
	t.Helper()
	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "postgis/postgis:16-3.5",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_DB":       "agrodb_test",
			"POSTGRES_USER":     "agro",
			"POSTGRES_PASSWORD": "agro123",
		},
		WaitingFor: wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).
			WithStartupTimeout(60 * time.Second),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("start postgres container: %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(context.Background()) })

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("container host: %v", err)
	}
	port, err := container.MappedPort(ctx, "5432")
	if err != nil {
		t.Fatalf("container port: %v", err)
	}

	conf := configs.LoadConfig()
	conf.Db.Dsn = fmt.Sprintf("postgres://agro:agro123@%s:%s/agrodb_test?sslmode=disable", host, port.Port())

	pool, err := db.NewPool(ctx, conf.Db)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := waitForPing(ctx, pool); err != nil {
		t.Fatalf("ping: %v", err)
	}

	if modules[0] == "all" {
		modules = []string{"iam", "catalog", "spatial", "agronomy", "production", "cultivation", "operations", "inventory", "weather", "system"}
	}

	for _, module := range modules {
		if err := applyMigrations(ctx, pool, module); err != nil {
			t.Fatalf("migrations %q: %v", module, err)
		}
	}

	return &TestDB{Pool: pool, DSN: conf.Db.Dsn}
}

func waitForPing(ctx context.Context, pool *pgxpool.Pool) error {
	deadline := time.Now().Add(15 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		if lastErr = pool.Ping(ctx); lastErr == nil {
			return nil
		}
		time.Sleep(300 * time.Millisecond)
	}
	return lastErr
}

func applyMigrations(ctx context.Context, pool *pgxpool.Pool, module string) error {
	dir := filepath.Join(migrationsRoot, module)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read dir %s: %w", dir, err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".up.sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	for _, f := range files {
		content, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			return fmt.Errorf("read %s: %w", f, err)
		}
		if _, err := pool.Exec(ctx, string(content)); err != nil {
			return fmt.Errorf("exec %s: %w", f, err)
		}
	}
	return nil
}

func CreateTestOrganization(t *testing.T, db *TestDB, ctx context.Context) vo.ID {
	t.Helper()
	ownerID := vo.NewID()
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO iam.organizations (id, name, is_active, created_at, updated_at)
		VALUES ($1, 'Test Farm', true, now(), now())
	`, ownerID)
	if err != nil {
		t.Fatalf("create org: %v", err)
	}
	return ownerID
}

func CreateTestLocation(t *testing.T, db *TestDB, ctx context.Context) vo.ID {
	t.Helper()

	locId := vo.NewID()
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO weather.locations (id, cell, created_at, updated_at)
		VALUES ($1, ST_SetSRID(ST_MakePoint($2, $3), 4326), now(), now())
	`, locId, 45.9, 30)
	if err != nil {
		t.Fatalf("create location: %v", err)
	}
	return locId
}

func CreateTestCultivatedItem(t *testing.T, db *TestDB, ctx context.Context) vo.ID {
	t.Helper()
	itemID := vo.NewID()
	profile := map[string]any{
		"agronomy": map[string]any{
			"ThermalRequirements": map[string]any{
				"BaseTemperature":  5,
				"UpperTemperature": 30,
			},
		},
	}
	profileJSON, err := json.Marshal(profile)
	if err != nil {
		t.Fatalf("marshal profile: %v", err)
	}
	_, err = db.Pool.Exec(ctx, `
		INSERT INTO catalog.cultivated_items (
			id, name, kind, category, family, growing_profile, metadata, created_at, updated_at
		) VALUES ($1, 'Чеснок', 'PLANT', 'VEGETABLE', 'Amaryllidaceae', $2, '{}', now(), now())
	`, itemID, profileJSON)
	if err != nil {
		t.Fatalf("create item: %v", err)
	}
	return itemID
}

// createTestProductionUnit — создаём BED в spatial.production_units.
func CreateTestProductionUnit(t *testing.T, db *TestDB, ctx context.Context, ownerID vo.ID) vo.ID {
	t.Helper()
	unitID := vo.NewID()
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO spatial.production_units (
			id, owner_id, type, sequence, status, code, area, properties, created_at, updated_at
		) VALUES (
			$1, $2, 'BED', 1, 'empty', $3, 0, '{}', now(), now()
		)
	`, unitID, ownerID, "TEST-BED-"+unitID.String())
	if err != nil {
		t.Fatalf("create production unit: %v", err)
	}
	return unitID
}

func CreateTestBatch(t *testing.T, db *TestDB, ctx context.Context, ownerID, unitID, itemID vo.ID, startedAt time.Time) vo.ID {
	t.Helper()
	batchID := vo.NewID()
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO cultivation.batches (
			id, owner_id, production_unit_id, cultivated_item_id,
			status, started_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, 'growing', $5, now(), now())
	`, batchID, ownerID, unitID, itemID, startedAt)
	if err != nil {
		t.Fatalf("create batch: %v", err)
	}
	return batchID
}
