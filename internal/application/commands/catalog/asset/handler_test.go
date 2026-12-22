package asset_test

import (
	"context"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/application/commands/catalog/asset"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/testutil"
)

func newUoW() *testutil.FakeUoW {
	return &testutil.FakeUoW{Outbox: testutil.NoopOutbox{}}
}

// --- Create ---

func TestHandler_Create_Success(t *testing.T) {
	h := asset.NewHandler(newUoW())

	resp, err := h.Create(testutil.UserCtx(), &asset.CreateCommand{
		Type:    "EQUIPMENT",
		Name:    "Трактор",
		Profile: []byte(`{"equipmentType":"TRACTOR"}`),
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

func TestHandler_Create_InvalidPayloadType(t *testing.T) {
	h := asset.NewHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), "not-a-command")
	if err == nil {
		t.Fatal("expected ErrInvalidCommandType")
	}
}

func TestHandler_Create_NoOrgInCtx(t *testing.T) {
	h := asset.NewHandler(newUoW())
	_, err := h.Create(context.Background(), &asset.CreateCommand{
		Type:    "EQUIPMENT",
		Name:    "Трактор",
		Profile: []byte(`{"equipmentType":"TRACTOR"}`),
	})
	if err == nil {
		t.Fatal("expected org-id-from-ctx error")
	}
}

func TestHandler_Create_InvalidProfile(t *testing.T) {
	h := asset.NewHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), &asset.CreateCommand{
		Type:    "EQUIPMENT",
		Name:    "Трактор",
		Profile: []byte(`{}`), // нет equipmentType
	})
	if err == nil {
		t.Fatal("expected profile validation error")
	}
}

func TestHandler_Create_InvalidAssetType(t *testing.T) {
	h := asset.NewHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), &asset.CreateCommand{
		Type:    "BOGUS",
		Name:    "X",
		Profile: []byte(`{"equipmentType":"TRACTOR"}`),
	})
	if err == nil {
		t.Fatal("expected invalid asset type error")
	}
}

// --- Archive ---

func TestHandler_Archive_Success(t *testing.T) {
	uow := newUoW()
	create := asset.NewHandler(uow)
	archive := asset.NewHandler(uow)

	ctx := testutil.UserCtx()
	resp, err := create.Create(ctx, &asset.CreateCommand{
		Type:    "EQUIPMENT",
		Name:    "Трактор",
		Profile: []byte(`{"equipmentType":"TRACTOR"}`),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := resp.(response.IdResponse).ID

	if _, err := archive.Archive(ctx, &asset.ArchiveCommand{ID: vo.ID(id)}); err != nil {
		t.Fatalf("archive: %v", err)
	}
}

func TestHandler_Archive_NotFound(t *testing.T) {
	h := asset.NewHandler(newUoW())
	_, err := h.Archive(testutil.UserCtx(), &asset.ArchiveCommand{
		ID: vo.ID("11111111-1111-1111-1111-111111111111"),
	})
	if err == nil {
		t.Fatal("expected not found")
	}
}

// --- Update ---

func TestHandler_Update_Success(t *testing.T) {
	uow := newUoW()
	create := asset.NewHandler(uow)
	update := asset.NewHandler(uow)

	ctx := testutil.UserCtx()
	resp, err := create.Create(ctx, &asset.CreateCommand{
		Type:    "EQUIPMENT",
		Name:    "Трактор",
		Profile: []byte(`{"equipmentType":"TRACTOR"}`),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := resp.(response.IdResponse).ID

	name := "Трактор МТЗ"
	brand := "МТЗ"
	if _, err := update.Update(ctx, &asset.UpdateCommand{
		ID:    vo.ID(id),
		Name:  &name,
		Brand: &brand,
	}); err != nil {
		t.Fatalf("update: %v", err)
	}
}

func TestHandler_Update_NotFound(t *testing.T) {
	h := asset.NewHandler(newUoW())
	name := "X"
	_, err := h.Update(testutil.UserCtx(), &asset.UpdateCommand{
		ID:   "11111111-1111-1111-1111-111111111111",
		Name: &name,
	})
	if err == nil {
		t.Fatal("expected not found")
	}
}
