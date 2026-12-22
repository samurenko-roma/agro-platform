package material_test

import (
	"context"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/application/commands/catalog/material"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/testutil"
)

func newUoW() *testutil.FakeUoW {
	return &testutil.FakeUoW{Outbox: testutil.NoopOutbox{}}
}

// --- Create ---

func TestHandler_Create_Success(t *testing.T) {
	h := material.NewHandler(newUoW())

	resp, err := h.Create(testutil.UserCtx(), &material.CreateCommand{
		Type:    "FERTILIZER",
		Name:    "Аммофос",
		Profile: []byte(`{"form":"GRANULAR","unit":"KG"}`),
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
	h := material.NewHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), "not-a-command")
	if err == nil {
		t.Fatal("expected ErrInvalidCommandType")
	}
}

func TestHandler_Create_NoOrgInCtx(t *testing.T) {
	h := material.NewHandler(newUoW())
	_, err := h.Create(context.Background(), &material.CreateCommand{
		Type:    "FERTILIZER",
		Name:    "Аммофос",
		Profile: []byte(`{"form":"GRANULAR","unit":"KG"}`),
	})
	if err == nil {
		t.Fatal("expected org-id-from-ctx error")
	}
}

func TestHandler_Create_InvalidProfile_MissingForm(t *testing.T) {
	h := material.NewHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), &material.CreateCommand{
		Type:    "FERTILIZER",
		Name:    "Аммофос",
		Profile: []byte(`{"unit":"KG"}`), // нет form
	})
	if err == nil {
		t.Fatal("expected profile validation error: form required")
	}
}

func TestHandler_Create_InvalidProfile_MissingUnit(t *testing.T) {
	h := material.NewHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), &material.CreateCommand{
		Type:    "FERTILIZER",
		Name:    "Аммофос",
		Profile: []byte(`{"form":"GRANULAR"}`), // нет unit
	})
	if err == nil {
		t.Fatal("expected profile validation error: unit required")
	}
}

func TestHandler_Create_InvalidMaterialType(t *testing.T) {
	h := material.NewHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), &material.CreateCommand{
		Type:    "BOGUS",
		Name:    "X",
		Profile: []byte(`{"form":"GRANULAR","unit":"KG"}`),
	})
	if err == nil {
		t.Fatal("expected invalid material type error")
	}
}

// --- Update ---

func TestHandler_Update_Success(t *testing.T) {
	uow := newUoW()
	create := material.NewHandler(uow)
	update := material.NewHandler(uow)

	ctx := testutil.UserCtx()
	resp, err := create.Create(ctx, &material.CreateCommand{
		Type:    "FERTILIZER",
		Name:    "Аммофос",
		Profile: []byte(`{"form":"GRANULAR","unit":"KG"}`),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := resp.(response.IdResponse).ID

	name := "Аммофос 12-52"
	brand := "Acme"
	if _, err := update.Update(ctx, &material.UpdateCommand{
		ID:    vo.ID(id),
		Name:  &name,
		Brand: &brand,
	}); err != nil {
		t.Fatalf("update: %v", err)
	}
}

func TestHandler_Update_NotFound(t *testing.T) {
	h := material.NewHandler(newUoW())
	name := "X"
	_, err := h.Update(testutil.UserCtx(), &material.UpdateCommand{
		ID:   "11111111-1111-1111-1111-111111111111",
		Name: &name,
	})
	if err == nil {
		t.Fatal("expected not found")
	}
}

func TestHandler_Update_Archived(t *testing.T) {
	uow := newUoW()
	create := material.NewHandler(uow)
	archive := material.NewHandler(uow)
	update := material.NewHandler(uow)

	ctx := testutil.UserCtx()
	resp, err := create.Create(ctx, &material.CreateCommand{
		Type:    "FERTILIZER",
		Name:    "Аммофос",
		Profile: []byte(`{"form":"GRANULAR","unit":"KG"}`),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := resp.(response.IdResponse).ID

	if _, err := archive.Archive(ctx, &material.ArchiveCommand{ID: vo.ID(id)}); err != nil {
		t.Fatalf("archive: %v", err)
	}

	name := "Новое имя"
	_, err = update.Update(ctx, &material.UpdateCommand{
		ID:   vo.ID(id),
		Name: &name,
	})
	if err == nil {
		t.Fatal("expected ErrMaterialArchived")
	}
}

func TestHandler_Update_EmptyName(t *testing.T) {
	uow := newUoW()
	create := material.NewHandler(uow)
	update := material.NewHandler(uow)

	ctx := testutil.UserCtx()
	resp, err := create.Create(ctx, &material.CreateCommand{
		Type:    "FERTILIZER",
		Name:    "Аммофос",
		Profile: []byte(`{"form":"GRANULAR","unit":"KG"}`),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := resp.(response.IdResponse).ID

	empty := ""
	_, err = update.Update(ctx, &material.UpdateCommand{
		ID:   vo.ID(id),
		Name: &empty,
	})
	if err == nil {
		t.Fatal("expected ErrNameRequired")
	}
}

// --- Archive ---

func TestHandler_Archive_Success(t *testing.T) {
	uow := newUoW()
	create := material.NewHandler(uow)
	archive := material.NewHandler(uow)

	ctx := testutil.UserCtx()
	resp, err := create.Create(ctx, &material.CreateCommand{
		Type:    "FERTILIZER",
		Name:    "Аммофос",
		Profile: []byte(`{"form":"GRANULAR","unit":"KG"}`),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := resp.(response.IdResponse).ID

	if _, err := archive.Archive(ctx, &material.ArchiveCommand{ID: vo.ID(id)}); err != nil {
		t.Fatalf("archive: %v", err)
	}
}

func TestHandler_Archive_NotFound(t *testing.T) {
	h := material.NewHandler(newUoW())
	_, err := h.Archive(testutil.UserCtx(), &material.ArchiveCommand{
		ID: vo.ID("11111111-1111-1111-1111-111111111111"),
	})
	if err == nil {
		t.Fatal("expected not found")
	}
}

func TestHandler_Archive_AlreadyArchived(t *testing.T) {
	uow := newUoW()
	create := material.NewHandler(uow)
	archive := material.NewHandler(uow)

	ctx := testutil.UserCtx()
	resp, err := create.Create(ctx, &material.CreateCommand{
		Type:    "FERTILIZER",
		Name:    "Аммофос",
		Profile: []byte(`{"form":"GRANULAR","unit":"KG"}`),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := resp.(response.IdResponse).ID

	if _, err := archive.Archive(ctx, &material.ArchiveCommand{ID: vo.ID(id)}); err != nil {
		t.Fatalf("first archive: %v", err)
	}
	if _, err := archive.Archive(ctx, &material.ArchiveCommand{ID: vo.ID(id)}); err == nil {
		t.Fatal("expected ErrMaterialArchived on second archive")
	}
}
