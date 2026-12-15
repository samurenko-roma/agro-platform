//go:build integration

package cultivation_test

import (
	"context"
	"errors"
	"testing"

	pl "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	repo "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/postgres/cultivation"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
	dbtest "github.com/samurenkoroma/agro-platform/internal/testutil/postgres"
)

func TestBatchSave_OwnerMismatch_ReturnsError(t *testing.T) {
	db := dbtest.NewTestDB(t, "iam", "spatial", "catalog", "cultivation")
	ctx := context.Background()

	// 1. Две организации
	org1 := dbtest.CreateTestOrganization(t, db, ctx)
	org2 := dbtest.CreateTestOrganization(t, db, ctx)

	// 2. ProductionUnit + CultivatedItem для org1
	unitID := dbtest.CreateTestProductionUnit(t, db, ctx, org1)
	itemID := dbtest.CreateTestCultivatedItem(t, db, ctx)

	// 3. Batch для org1
	r := repo.NewBatchRepository(db.Pool)
	b, err := pl.New(org1, unitID, itemID, nil, nil, nil)
	if err != nil {
		t.Fatalf("batch.New: %v", err)
	}
	if err := r.Save(ctx, b); err != nil {
		t.Fatalf("save: %v", err)
	}

	// 4. Тот же ID, но owner_id = org2 → ErrOwnerMismatch
	b.OwnerID = org2
	err = r.Save(ctx, b)
	if !errors.Is(err, repository.ErrOwnerMismatch) {
		t.Fatalf("expected ErrOwnerMismatch, got %v", err)
	}
}
