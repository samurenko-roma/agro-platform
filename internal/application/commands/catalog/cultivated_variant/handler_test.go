package cultivatedvariant_test

import (
	"errors"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/application/commands/catalog/cultivated_item"
	"github.com/samurenkoroma/agro-platform/internal/application/commands/catalog/cultivated_variant"
	cv "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_variant"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/testutil"
)

func newUoW() *testutil.FakeUoW {
	return &testutil.FakeUoW{Outbox: testutil.NoopOutbox{}}
}

func createItem(t *testing.T, uow *testutil.FakeUoW, name, kind, category, family string) vo.ID {
	t.Helper()
	h := cultivateditem.NewHandler(uow)
	resp, err := h.Create(testutil.UserCtx(), &cultivateditem.CreateItemCommand{
		Name: name, Kind: kind, Category: category, Family: family,
	})
	if err != nil {
		t.Fatalf("create parent item: %v", err)
	}
	return vo.ID(resp.(response.IdResponse).ID)
}

const (
	validVarietyProfileJSON = `{"Maturity":{"DaysToHarvest":10}}`
	validBreedProfileJSON   = `{"AverageWeightKg":0}`
	validStrainProfileJSON  = `{"CycleDays":30,"FruitingTempRange":{"min":10,"max":25}}`
)

// --- Create: happy paths ---

func TestHandler_Create_Variety_ForPlant(t *testing.T) {
	uow := newUoW()
	itemID := createItem(t, uow, "Чеснок", "PLANT", "VEGETABLE", "Amaryllidaceae")

	h := cultivatedvariant.NewHandler(uow)
	resp, err := h.Create(testutil.UserCtx(), &cultivatedvariant.CreateVariantCommand{
		CultivatedItemID: itemID,
		Name:             "Любаша",
		VariantType:      "VARIETY",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	idResp, ok := resp.(response.IdResponse)
	if !ok {
		t.Fatalf("expected response.IdResponse, got %T", resp)
	}
	if idResp.ID == "" {
		t.Error("expected non-empty id")
	}
}

func TestHandler_Create_Strain_ForMushroom(t *testing.T) {
	uow := newUoW()
	itemID := createItem(t, uow, "Шиитаке", "MUSHROOM", "EDIBLE", "Omphalotaceae")

	h := cultivatedvariant.NewHandler(uow)
	_, err := h.Create(testutil.UserCtx(), &cultivatedvariant.CreateVariantCommand{
		CultivatedItemID: itemID,
		Name:             "Штамм-1",
		VariantType:      "STRAIN",
	})
	if err != nil {
		t.Fatalf("Create strain: %v", err)
	}
}

func TestHandler_Create_Breed_ForAnimal(t *testing.T) {
	uow := newUoW()
	itemID := createItem(t, uow, "Курица", "ANIMAL", "POULTRY", "Phasianidae")

	h := cultivatedvariant.NewHandler(uow)
	_, err := h.Create(testutil.UserCtx(), &cultivatedvariant.CreateVariantCommand{
		CultivatedItemID: itemID,
		Name:             "Ломан Браун",
		VariantType:      "BREED",
	})
	if err != nil {
		t.Fatalf("Create breed: %v", err)
	}
}

func TestHandler_Create_WithBreeder(t *testing.T) {
	uow := newUoW()
	itemID := createItem(t, uow, "Чеснок", "PLANT", "VEGETABLE", "Amaryllidaceae")

	h := cultivatedvariant.NewHandler(uow)
	breeder := "ВНИИССОК"
	if _, err := h.Create(testutil.UserCtx(), &cultivatedvariant.CreateVariantCommand{
		CultivatedItemID: itemID,
		Name:             "Любаша",
		VariantType:      "VARIETY",
		Breeder:          &breeder,
	}); err != nil {
		t.Fatalf("Create with breeder: %v", err)
	}
}

func TestHandler_Create_Variety_WithProfile(t *testing.T) {
	uow := newUoW()
	itemID := createItem(t, uow, "Чеснок", "PLANT", "VEGETABLE", "Amaryllidaceae")

	h := cultivatedvariant.NewHandler(uow)
	_, err := h.Create(testutil.UserCtx(), &cultivatedvariant.CreateVariantCommand{
		CultivatedItemID: itemID,
		Name:             "Любаша",
		VariantType:      "VARIETY",
		VariantProfile:   []byte(validVarietyProfileJSON),
	})
	if err != nil {
		t.Fatalf("Create with variety profile: %v", err)
	}
}

func TestHandler_Create_Breed_WithProfile(t *testing.T) {
	uow := newUoW()
	itemID := createItem(t, uow, "Курица", "ANIMAL", "POULTRY", "Phasianidae")

	h := cultivatedvariant.NewHandler(uow)
	_, err := h.Create(testutil.UserCtx(), &cultivatedvariant.CreateVariantCommand{
		CultivatedItemID: itemID,
		Name:             "Ломан Браун",
		VariantType:      "BREED",
		VariantProfile:   []byte(validBreedProfileJSON),
	})
	if err != nil {
		t.Fatalf("Create with breed profile: %v", err)
	}
}

func TestHandler_Create_Strain_WithProfile(t *testing.T) {
	uow := newUoW()
	itemID := createItem(t, uow, "Шиитаке", "MUSHROOM", "EDIBLE", "Omphalotaceae")

	h := cultivatedvariant.NewHandler(uow)
	_, err := h.Create(testutil.UserCtx(), &cultivatedvariant.CreateVariantCommand{
		CultivatedItemID: itemID,
		Name:             "Штамм-1",
		VariantType:      "STRAIN",
		VariantProfile:   []byte(validStrainProfileJSON),
	})
	if err != nil {
		t.Fatalf("Create with strain profile: %v", err)
	}
}

// --- Create: errors ---

func TestHandler_Create_InvalidPayloadType(t *testing.T) {
	h := cultivatedvariant.NewHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), "not-a-command")
	if err == nil {
		t.Fatal("expected ErrInvalidCommandType")
	}
}

func TestHandler_Create_InvalidVariantType(t *testing.T) {
	uow := newUoW()
	itemID := createItem(t, uow, "Чеснок", "PLANT", "VEGETABLE", "Amaryllidaceae")

	h := cultivatedvariant.NewHandler(uow)
	_, err := h.Create(testutil.UserCtx(), &cultivatedvariant.CreateVariantCommand{
		CultivatedItemID: itemID,
		Name:             "X",
		VariantType:      "BOGUS",
	})
	if !errors.Is(err, cv.ErrInvalidVariantType) {
		t.Fatalf("expected ErrInvalidVariantType, got %v", err)
	}
}

func TestHandler_Create_ParentNotFound(t *testing.T) {
	h := cultivatedvariant.NewHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), &cultivatedvariant.CreateVariantCommand{
		CultivatedItemID: vo.ID("11111111-1111-1111-1111-111111111111"),
		Name:             "Любаша",
		VariantType:      "VARIETY",
	})
	if err == nil {
		t.Fatal("expected parent not found")
	}
}

func TestHandler_Create_Incompatible_PlantWithStrain(t *testing.T) {
	uow := newUoW()
	itemID := createItem(t, uow, "Чеснок", "PLANT", "VEGETABLE", "Amaryllidaceae")

	h := cultivatedvariant.NewHandler(uow)
	_, err := h.Create(testutil.UserCtx(), &cultivatedvariant.CreateVariantCommand{
		CultivatedItemID: itemID,
		Name:             "X",
		VariantType:      "STRAIN",
	})
	if !errors.Is(err, cv.ErrIncompatibleVariant) {
		t.Fatalf("expected ErrIncompatibleVariant, got %v", err)
	}
}

func TestHandler_Create_Incompatible_AnimalWithVariety(t *testing.T) {
	uow := newUoW()
	itemID := createItem(t, uow, "Курица", "ANIMAL", "POULTRY", "Phasianidae")

	h := cultivatedvariant.NewHandler(uow)
	_, err := h.Create(testutil.UserCtx(), &cultivatedvariant.CreateVariantCommand{
		CultivatedItemID: itemID,
		Name:             "X",
		VariantType:      "VARIETY",
	})
	if !errors.Is(err, cv.ErrIncompatibleVariant) {
		t.Fatalf("expected ErrIncompatibleVariant, got %v", err)
	}
}

func TestHandler_Create_Duplicate(t *testing.T) {
	uow := newUoW()
	itemID := createItem(t, uow, "Чеснок", "PLANT", "VEGETABLE", "Amaryllidaceae")

	h := cultivatedvariant.NewHandler(uow)
	ctx := testutil.UserCtx()
	cmd := &cultivatedvariant.CreateVariantCommand{
		CultivatedItemID: itemID,
		Name:             "Любаша",
		VariantType:      "VARIETY",
	}
	if _, err := h.Create(ctx, cmd); err != nil {
		t.Fatalf("first create: %v", err)
	}
	_, err := h.Create(ctx, cmd)
	if !errors.Is(err, cultivatedvariant.ErrVariantAlreadyExists) {
		t.Fatalf("expected ErrVariantAlreadyExists, got %v", err)
	}
}

func TestHandler_Create_EmptyProfile_Error(t *testing.T) {
	uow := newUoW()
	itemID := createItem(t, uow, "Чеснок", "PLANT", "VEGETABLE", "Amaryllidaceae")

	h := cultivatedvariant.NewHandler(uow)
	_, err := h.Create(testutil.UserCtx(), &cultivatedvariant.CreateVariantCommand{
		CultivatedItemID: itemID,
		Name:             "Любаша",
		VariantType:      "VARIETY",
		VariantProfile:   []byte(`{}`),
	})
	if !errors.Is(err, cv.ErrProfileRequired) {
		t.Fatalf("expected ErrProfileRequired for {}, got %v", err)
	}
}

func TestHandler_Create_InvalidProfile_StrainZeroCycle(t *testing.T) {
	uow := newUoW()
	itemID := createItem(t, uow, "Шиитаке", "MUSHROOM", "EDIBLE", "Omphalotaceae")

	h := cultivatedvariant.NewHandler(uow)
	_, err := h.Create(testutil.UserCtx(), &cultivatedvariant.CreateVariantCommand{
		CultivatedItemID: itemID,
		Name:             "Штамм-1",
		VariantType:      "STRAIN",
		VariantProfile:   []byte(`{"CycleDays":0,"FruitingTempRange":{"min":10,"max":25}}`),
	})
	if !errors.Is(err, cv.ErrInvalidCycleDays) {
		t.Fatalf("expected ErrInvalidCycleDays, got %v", err)
	}
}

// --- Archive ---

func TestHandler_Archive_Success(t *testing.T) {
	uow := newUoW()
	itemID := createItem(t, uow, "Чеснок", "PLANT", "VEGETABLE", "Amaryllidaceae")

	create := cultivatedvariant.NewHandler(uow)
	archive := cultivatedvariant.NewHandler(uow)

	ctx := testutil.UserCtx()
	resp, err := create.Create(ctx, &cultivatedvariant.CreateVariantCommand{
		CultivatedItemID: itemID,
		Name:             "Любаша",
		VariantType:      "VARIETY",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := resp.(response.IdResponse).ID

	if _, err := archive.Archive(ctx, &cultivatedvariant.ArchiveCommand{ID: vo.ID(id)}); err != nil {
		t.Fatalf("archive: %v", err)
	}
}

func TestHandler_Archive_NotFound(t *testing.T) {
	h := cultivatedvariant.NewHandler(newUoW())
	_, err := h.Archive(testutil.UserCtx(), &cultivatedvariant.ArchiveCommand{
		ID: vo.ID("11111111-1111-1111-1111-111111111111"),
	})
	if err == nil {
		t.Fatal("expected not found")
	}
}

func TestHandler_Archive_AlreadyArchived(t *testing.T) {
	uow := newUoW()
	itemID := createItem(t, uow, "Чеснок", "PLANT", "VEGETABLE", "Amaryllidaceae")

	create := cultivatedvariant.NewHandler(uow)
	archive := cultivatedvariant.NewHandler(uow)

	ctx := testutil.UserCtx()
	resp, err := create.Create(ctx, &cultivatedvariant.CreateVariantCommand{
		CultivatedItemID: itemID,
		Name:             "Любаша",
		VariantType:      "VARIETY",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := resp.(response.IdResponse).ID

	if _, err := archive.Archive(ctx, &cultivatedvariant.ArchiveCommand{ID: vo.ID(id)}); err != nil {
		t.Fatalf("first archive: %v", err)
	}
	_, err = archive.Archive(ctx, &cultivatedvariant.ArchiveCommand{ID: vo.ID(id)})
	if !errors.Is(err, cv.ErrAlreadyArchived) {
		t.Fatalf("expected ErrAlreadyArchived, got %v", err)
	}
}

func TestHandler_Archive_InvalidPayloadType(t *testing.T) {
	h := cultivatedvariant.NewHandler(newUoW())
	_, err := h.Archive(testutil.UserCtx(), "not-a-command")
	if err == nil {
		t.Fatal("expected ErrInvalidCommandType")
	}
}
