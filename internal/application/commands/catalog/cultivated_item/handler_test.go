package cultivateditem_test

import (
	"errors"
	"testing"

	cultivateditem "github.com/samurenkoroma/agro-platform/internal/application/commands/catalog/cultivated_item"
	ci "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/testutil"
)

func newUoW() *testutil.FakeUoW {
	return &testutil.FakeUoW{Outbox: testutil.NoopOutbox{}}
}

// Валидные минимальные профили (по Validate()).
const (
	validAgronomyJSON  = `{"agronomy":{}}`
	validMycologyJSON  = `{"mycology":{"cycleDays":30,"fruitingTemperature":{"min":10,"max":25},"incubationTemperature":{"min":15,"max":20},"humidity":{"min":60,"max":80}}}`
	validHusbandryJSON = `{"husbandry":{}}`
)

// --- Create: happy paths ---

func TestHandler_Create_Plant_NoProfile(t *testing.T) {
	h := cultivateditem.NewHandler(newUoW())

	resp, err := h.Create(testutil.UserCtx(), &cultivateditem.CreateItemCommand{
		Name:     "Чеснок",
		Kind:     "PLANT",
		Category: "VEGETABLE",
		Family:   "Amaryllidaceae",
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

func TestHandler_Create_Plant_WithProfile(t *testing.T) {
	h := cultivateditem.NewHandler(newUoW())

	_, err := h.Create(testutil.UserCtx(), &cultivateditem.CreateItemCommand{
		Name:           "Чеснок",
		Kind:           "PLANT",
		Category:       "VEGETABLE",
		Family:         "Amaryllidaceae",
		GrowingProfile: []byte(validAgronomyJSON),
	})
	if err != nil {
		t.Fatalf("Create with profile: %v", err)
	}
}

func TestHandler_Create_Mushroom_WithProfile(t *testing.T) {
	h := cultivateditem.NewHandler(newUoW())

	_, err := h.Create(testutil.UserCtx(), &cultivateditem.CreateItemCommand{
		Name:           "Шиитаке",
		Kind:           "MUSHROOM",
		Category:       "EDIBLE",
		Family:         "Omphalotaceae",
		GrowingProfile: []byte(validMycologyJSON),
	})
	if err != nil {
		t.Fatalf("Create mushroom: %v", err)
	}
}

func TestHandler_Create_Animal_WithProfile(t *testing.T) {
	h := cultivateditem.NewHandler(newUoW())

	_, err := h.Create(testutil.UserCtx(), &cultivateditem.CreateItemCommand{
		Name:           "Курица",
		Kind:           "ANIMAL",
		Category:       "POULTRY",
		Family:         "Phasianidae",
		GrowingProfile: []byte(validHusbandryJSON),
	})
	if err != nil {
		t.Fatalf("Create animal: %v", err)
	}
}

// --- Create: errors ---

func TestHandler_Create_InvalidPayloadType(t *testing.T) {
	h := cultivateditem.NewHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), "not-a-command")
	if err == nil {
		t.Fatal("expected ErrInvalidCommandType")
	}
}

func TestHandler_Create_InvalidKind(t *testing.T) {
	h := cultivateditem.NewHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), &cultivateditem.CreateItemCommand{
		Name: "X", Kind: "BACTERIA", Category: "VEGETABLE", Family: "Y",
	})
	if !errors.Is(err, ci.ErrInvalidKind) {
		t.Fatalf("expected ErrInvalidKind, got %v", err)
	}
}

func TestHandler_Create_CategoryKindMismatch(t *testing.T) {
	h := cultivateditem.NewHandler(newUoW())
	// kind=ANIMAL, category=VEGETABLE — несовместимо
	_, err := h.Create(testutil.UserCtx(), &cultivateditem.CreateItemCommand{
		Name: "Корова", Kind: "ANIMAL", Category: "VEGETABLE", Family: "Bovidae",
	})
	if !errors.Is(err, ci.ErrInvalidCategory) {
		t.Fatalf("expected ErrInvalidCategory, got %v", err)
	}
}

func TestHandler_Create_Duplicate(t *testing.T) {
	uow := newUoW()
	h := cultivateditem.NewHandler(uow)

	ctx := testutil.UserCtx()
	cmd := &cultivateditem.CreateItemCommand{
		Name: "Чеснок", Kind: "PLANT", Category: "VEGETABLE", Family: "Amaryllidaceae",
	}
	if _, err := h.Create(ctx, cmd); err != nil {
		t.Fatalf("first create: %v", err)
	}
	_, err := h.Create(ctx, cmd)
	if !errors.Is(err, cultivateditem.ErrItemAlreadyExists) {
		t.Fatalf("expected ErrItemAlreadyExists, got %v", err)
	}
}

func TestHandler_Create_ProfileKindMismatch(t *testing.T) {
	h := cultivateditem.NewHandler(newUoW())
	// kind=PLANT, но профиль mycology — decodeGrowingProfile вернёт MycologyProfile,
	// а SetGrowingProfile увидит Kind()=MUSHROOM != PLANT → ErrProfileKindMismatch.
	_, err := h.Create(testutil.UserCtx(), &cultivateditem.CreateItemCommand{
		Name:           "Чеснок",
		Kind:           "PLANT",
		Category:       "VEGETABLE",
		Family:         "Amaryllidaceae",
		GrowingProfile: []byte(validMycologyJSON),
	})
	if !errors.Is(err, ci.ErrProfileKindMismatch) {
		t.Fatalf("expected ErrProfileKindMismatch, got %v", err)
	}
}

func TestHandler_Create_EmptyProfileJSON_Mismatch(t *testing.T) {
	h := cultivateditem.NewHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), &cultivateditem.CreateItemCommand{
		Name: "Чеснок", Kind: "PLANT", Category: "VEGETABLE", Family: "Amaryllidaceae",
		GrowingProfile: []byte(`{}`),
	})
	if !errors.Is(err, ci.ErrProfileKindMismatch) {
		t.Fatalf("expected ErrProfileKindMismatch for empty profile, got %v", err)
	}
}

func TestHandler_Create_InvalidProfile_Agronomy(t *testing.T) {
	h := cultivateditem.NewHandler(newUoW())
	// BaseTemperature > UpperTemperature
	_, err := h.Create(testutil.UserCtx(), &cultivateditem.CreateItemCommand{
		Name:           "Чеснок",
		Kind:           "PLANT",
		Category:       "VEGETABLE",
		Family:         "Amaryllidaceae",
		GrowingProfile: []byte(`{"agronomy":{"thermalRequirements":{"baseTemperature":30,"upperTemperature":10}}}`),
	})
	if !errors.Is(err, ci.ErrInvalidThermalRange) {
		t.Fatalf("expected ErrInvalidThermalRange, got %v", err)
	}
}

func TestHandler_Create_InvalidProfile_Mycology(t *testing.T) {
	h := cultivateditem.NewHandler(newUoW())
	// CycleDays <= 0
	_, err := h.Create(testutil.UserCtx(), &cultivateditem.CreateItemCommand{
		Name:           "Шиитаке",
		Kind:           "MUSHROOM",
		Category:       "EDIBLE",
		Family:         "Omphalotaceae",
		GrowingProfile: []byte(`{"mycology":{"cycleDays":0}}`),
	})
	if !errors.Is(err, ci.ErrInvalidCycleDays) {
		t.Fatalf("expected ErrInvalidCycleDays, got %v", err)
	}
}

// --- UpdateProfile ---

func TestHandler_UpdateProfile_Success(t *testing.T) {
	uow := newUoW()
	create := cultivateditem.NewHandler(uow)
	update := cultivateditem.NewHandler(uow)

	ctx := testutil.UserCtx()
	resp, err := create.Create(ctx, &cultivateditem.CreateItemCommand{
		Name: "Чеснок", Kind: "PLANT", Category: "VEGETABLE", Family: "Amaryllidaceae",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := resp.(response.IdResponse).ID

	if _, err := update.UpdateProfile(ctx, &cultivateditem.UpdateProfileCommand{
		ID:             vo.ID(id),
		GrowingProfile: []byte(validAgronomyJSON),
	}); err != nil {
		t.Fatalf("update_profile: %v", err)
	}
}

func TestHandler_UpdateProfile_NotFound(t *testing.T) {
	h := cultivateditem.NewHandler(newUoW())
	_, err := h.UpdateProfile(testutil.UserCtx(), &cultivateditem.UpdateProfileCommand{
		ID:             vo.ID("11111111-1111-1111-1111-111111111111"),
		GrowingProfile: []byte(validAgronomyJSON),
	})
	if err == nil {
		t.Fatal("expected not found")
	}
}

func TestHandler_UpdateProfile_InvalidPayloadType(t *testing.T) {
	h := cultivateditem.NewHandler(newUoW())
	_, err := h.UpdateProfile(testutil.UserCtx(), "not-a-command")
	if err == nil {
		t.Fatal("expected ErrInvalidCommandType")
	}
}

func TestHandler_UpdateProfile_InvalidJSON(t *testing.T) {
	uow := newUoW()
	create := cultivateditem.NewHandler(uow)
	update := cultivateditem.NewHandler(uow)

	ctx := testutil.UserCtx()
	resp, _ := create.Create(ctx, &cultivateditem.CreateItemCommand{
		Name: "Чеснок", Kind: "PLANT", Category: "VEGETABLE", Family: "Amaryllidaceae",
	})
	id := resp.(response.IdResponse).ID

	_, err := update.UpdateProfile(ctx, &cultivateditem.UpdateProfileCommand{
		ID:             vo.ID(id),
		GrowingProfile: []byte(`not-json`),
	})
	if err == nil {
		t.Fatal("expected json unmarshal error")
	}
}

func TestHandler_UpdateProfile_KindMismatch(t *testing.T) {
	uow := newUoW()
	create := cultivateditem.NewHandler(uow)
	update := cultivateditem.NewHandler(uow)

	ctx := testutil.UserCtx()
	resp, err := create.Create(ctx, &cultivateditem.CreateItemCommand{
		Name: "Чеснок", Kind: "PLANT", Category: "VEGETABLE", Family: "Amaryllidaceae",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := resp.(response.IdResponse).ID

	// item.Kind=PLANT, а профиль mycology → decodeGrowingProfile вернёт MycologyProfile → SetGrowingProfile → ErrProfileKindMismatch
	_, err = update.UpdateProfile(ctx, &cultivateditem.UpdateProfileCommand{
		ID:             vo.ID(id),
		GrowingProfile: []byte(validMycologyJSON),
	})
	if !errors.Is(err, ci.ErrProfileKindMismatch) {
		t.Fatalf("expected ErrProfileKindMismatch, got %v", err)
	}
}

// --- Archive ---

func TestHandler_Archive_Success(t *testing.T) {
	uow := newUoW()
	create := cultivateditem.NewHandler(uow)
	archive := cultivateditem.NewHandler(uow)

	ctx := testutil.UserCtx()
	resp, err := create.Create(ctx, &cultivateditem.CreateItemCommand{
		Name: "Чеснок", Kind: "PLANT", Category: "VEGETABLE", Family: "Amaryllidaceae",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := resp.(response.IdResponse).ID

	// Archive возвращает (nil, nil) — по хендлеру.
	if _, err := archive.Archive(ctx, &cultivateditem.ArchiveCommand{ID: vo.ID(id)}); err != nil {
		t.Fatalf("archive: %v", err)
	}
}

func TestHandler_Archive_NotFound(t *testing.T) {
	h := cultivateditem.NewHandler(newUoW())
	_, err := h.Archive(testutil.UserCtx(), &cultivateditem.ArchiveCommand{
		ID: vo.ID("11111111-1111-1111-1111-111111111111"),
	})
	if err == nil {
		t.Fatal("expected not found")
	}
}

func TestHandler_Archive_AlreadyArchived(t *testing.T) {
	uow := newUoW()
	create := cultivateditem.NewHandler(uow)
	archive := cultivateditem.NewHandler(uow)

	ctx := testutil.UserCtx()
	resp, err := create.Create(ctx, &cultivateditem.CreateItemCommand{
		Name: "Чеснок", Kind: "PLANT", Category: "VEGETABLE", Family: "Amaryllidaceae",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := resp.(response.IdResponse).ID

	if _, err := archive.Archive(ctx, &cultivateditem.ArchiveCommand{ID: vo.ID(id)}); err != nil {
		t.Fatalf("first archive: %v", err)
	}
	_, err = archive.Archive(ctx, &cultivateditem.ArchiveCommand{ID: vo.ID(id)})
	if !errors.Is(err, ci.ErrAlreadyArchived) {
		t.Fatalf("expected ErrAlreadyArchived, got %v", err)
	}
}

func TestHandler_Archive_InvalidPayloadType(t *testing.T) {
	h := cultivateditem.NewHandler(newUoW())
	_, err := h.Archive(testutil.UserCtx(), "not-a-command")
	if err == nil {
		t.Fatal("expected ErrInvalidCommandType")
	}
}

// --- No org in ctx ---
// cultivateditem — глобальный справочник, OrgIDFromCtx в хендлере не вызывается.
// Если в вашей версии вызывается — раскомментируйте.

// func TestHandler_Create_NoOrgInCtx(t *testing.T) {
// 	h := cultivateditem.NewHandler(newUoW())
// 	_, err := h.Create(context.Background(), &cultivateditem.CreateItemCommand{
// 		Name: "Чеснок", Kind: "PLANT", Category: "VEGETABLE", Family: "Amaryllidaceae",
// 	})
// 	if err == nil { t.Fatal("expected org-id-from-ctx error") }
// }
