//go:build integration

package cultivation_test

import (
	"context"
	"errors"
	"testing"

	pl "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	repo "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/postgres/cultivation"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
	dbtest "github.com/samurenkoroma/agro-platform/internal/testutil/postgres"
)

func TestBatchSave_OwnerMismatch_ReturnsError(t *testing.T) {
	db := dbtest.NewTestDB(t, "iam", "cultivation", "catalog", "spatial")
	ctx := context.Background()

	// 1. Создать две организации (для FK)
	org1, org2 := vo.NewID(), vo.NewID()
	createOrg(t, db, org1)
	createOrg(t, db, org2)

	// 2. Создать production_unit + cultivated_item для org1 (FK)
	unitID := createUnit(t, db, org1)
	itemID := createItem(t, db, org1)

	// 3. Создать batch для org1 через репозиторий
	r := repo.NewBatchRepository(db.Pool)
	b := pl.New(org1, unitID, itemID, nil, nil, nil)
	if err := r.Save(ctx, b); err != nil {
		t.Fatalf("save: %v", err)
	}

	// 4. Попытаться сохранить тот же ID, но owner_id = org2
	b.OwnerID = org2
	err := r.Save(ctx, b)
	if !errors.Is(err, repository.ErrOwnerMismatch) {
		t.Fatalf("expected ErrOwnerMismatch, got %v", err)
	}
}
