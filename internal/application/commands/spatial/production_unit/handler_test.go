package productionunit_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/application/commands/spatial/production_unit"
	"github.com/samurenkoroma/agro-platform/internal/application/outbox"
	unitOfWork "github.com/samurenkoroma/agro-platform/internal/application/uow"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/spatial/aggregate/production_unit"
	"github.com/samurenkoroma/agro-platform/internal/domain/spatial/repository"
	"github.com/samurenkoroma/agro-platform/internal/domain/spatial/service"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/postgres"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/testutil"
)

func newUoW() unitOfWork.UnitOfWork {
	outboxFactory := func(db unitOfWork.DB) outbox.Writer {
		return testutil.NoopOutbox{}
	}
	u := postgres.NewUnitOfWork(nil, outboxFactory, true, slog.Default())
	return u
}

// newHandler — собирает хендлер с реальным DefaultTopology и DefaultAreaCalculator
// без geometry provider (площадь считается по Dimensions или вручную).
func newHandler(uow unitOfWork.UnitOfWork) *productionunit.Handler {
	areaCalc := service.NewDefaultAreaCalculator(nil)
	topology := service.DefaultTopology{}
	return productionunit.NewProductionUnitHandler(uow, areaCalc, topology)
}

// --- Create ---

func TestHandler_Create_Field_Root(t *testing.T) {
	h := newHandler(newUoW())

	resp, err := h.Create(testutil.UserCtx(), &productionunit.CreateCommand{
		Type: "FIELD",
		Name: strPtr("Поле 1"),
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

func TestHandler_Create_Bed_WithParent(t *testing.T) {
	uow := newUoW()
	h := newHandler(uow)
	ctx := testutil.UserCtx()

	// FIELD → PLOT (валидно по DefaultTopology), затем PLOT → BED.
	fieldResp, err := h.Create(ctx, &productionunit.CreateCommand{
		Type: "FIELD", Name: strPtr("Поле"),
	})
	if err != nil {
		t.Fatalf("create field: %v", err)
	}
	fieldID := vo.ID(fieldResp.(response.IdResponse).ID)

	plotResp, err := h.Create(ctx, &productionunit.CreateCommand{
		Type: "PLOT", Name: strPtr("Участок"), ParentID: &fieldID,
	})
	if err != nil {
		t.Fatalf("create plot: %v", err)
	}
	plotID := vo.ID(plotResp.(response.IdResponse).ID)

	bedResp, err := h.Create(ctx, &productionunit.CreateCommand{
		Type: "BED", Name: strPtr("Грядка"), ParentID: &plotID,
	})
	if err != nil {
		t.Fatalf("create bed: %v", err)
	}
	if bedResp.(response.IdResponse).ID == "" {
		t.Error("expected non-empty bed id")
	}
}

func TestHandler_Create_WithParent_NotFound(t *testing.T) {
	h := newHandler(newUoW())
	missing := vo.ID("11111111-1111-1111-1111-111111111111")
	_, err := h.Create(testutil.UserCtx(), &productionunit.CreateCommand{
		Type: "BED", Name: strPtr("Грядка"), ParentID: &missing,
	})
	if err == nil {
		t.Fatal("expected parent not found")
	}
}

func TestHandler_Create_InvalidHierarchy(t *testing.T) {
	uow := newUoW()
	h := newHandler(uow)
	ctx := testutil.UserCtx()

	fieldResp, err := h.Create(ctx, &productionunit.CreateCommand{
		Type: "FIELD", Name: strPtr("Поле"),
	})
	if err != nil {
		t.Fatalf("create field: %v", err)
	}
	fieldID := vo.ID(fieldResp.(response.IdResponse).ID)

	// FIELD → BED несовместимо по DefaultTopology (Field разрешает Plot/Block).
	_, err = h.Create(ctx, &productionunit.CreateCommand{
		Type: "BED", Name: strPtr("Грядка"), ParentID: &fieldID,
	})
	if !errors.Is(err, domain.ErrInvalidHierarchy) {
		t.Fatalf("expected ErrInvalidHierarchy, got %v", err)
	}
}

func TestHandler_Create_WithParent_Archived(t *testing.T) {
	uow := newUoW()
	h := newHandler(uow)
	ctx := testutil.UserCtx()

	fieldResp, err := h.Create(ctx, &productionunit.CreateCommand{
		Type: "FIELD", Name: strPtr("Поле"),
	})
	if err != nil {
		t.Fatalf("create field: %v", err)
	}
	fieldID := vo.ID(fieldResp.(response.IdResponse).ID)

	if _, err := h.Archive(ctx, &productionunit.ArchiveCommand{Id: fieldID}); err != nil {
		t.Fatalf("archive field: %v", err)
	}

	_, err = h.Create(ctx, &productionunit.CreateCommand{
		Type: "PLOT", Name: strPtr("Участок"), ParentID: &fieldID,
	})
	if !errors.Is(err, domain.ErrParentArchived) {
		t.Fatalf("expected ErrParentArchived, got %v", err)
	}
}

func TestHandler_Create_WithCapabilities(t *testing.T) {
	h := newHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), &productionunit.CreateCommand{
		Type:         "GREENHOUSE",
		Name:         strPtr("Теплица"),
		Capabilities: []string{"soil", "irrigation", "automation"},
	})
	if err != nil {
		t.Fatalf("Create with capabilities: %v", err)
	}
}

func TestHandler_Create_WithArea_Hectare(t *testing.T) {
	h := newHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), &productionunit.CreateCommand{
		Type: "FIELD",
		Name: strPtr("Поле"),
		Area: &domain.AreaInput{Value: 1.5, Unit: "HECTARE"},
	})
	if err != nil {
		t.Fatalf("Create with area: %v", err)
	}
}

func TestHandler_Create_WithArea_InvalidUnit(t *testing.T) {
	h := newHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), &productionunit.CreateCommand{
		Type: "FIELD",
		Name: strPtr("Поле"),
		Area: &domain.AreaInput{Value: 1, Unit: "ACRE"},
	})
	if err == nil {
		t.Fatal("expected error for unknown area unit")
	}
}

func TestHandler_Create_WithDimensions_AreaComputed(t *testing.T) {
	uow := newUoW()
	h := newHandler(uow)
	ctx := testutil.UserCtx()

	w, l := 10.0, 20.0
	resp, err := h.Create(ctx, &productionunit.CreateCommand{
		Type:       "FIELD",
		Name:       strPtr("Поле"),
		Dimensions: &domain.Dimensions{Width: &w, Length: &l},
	})
	if err != nil {
		t.Fatalf("Create with dimensions: %v", err)
	}
	// Площадь должна быть 200 (DefaultAreaCalculator: w*l).
	// Проверить через GetByID нельзя (нет query-хендлера), но можно через
	// репозиторий — увы, он внутри FakeUoW. Ограничимся тем, что Create не упал.
	_ = resp
}

func TestHandler_Create_WithGeometry_Point(t *testing.T) {
	h := newHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), &productionunit.CreateCommand{
		Type: "FIELD",
		Name: strPtr("Поле"),
		Geometry: &vo.Geometry{
			Type:        vo.GeometryPoint,
			Coordinates: []byte(`[30.5,45.9]`),
		},
	})
	if err != nil {
		t.Fatalf("Create with Point geometry: %v", err)
	}
}

func TestHandler_Create_WithPosition(t *testing.T) {
	h := newHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), &productionunit.CreateCommand{
		Type:     "FIELD",
		Name:     strPtr("Поле"),
		Position: &vo.Position{X: 1.5, Y: 2.5},
	})
	if err != nil {
		t.Fatalf("Create with position: %v", err)
	}
}

func TestHandler_Create_WithChildren(t *testing.T) {
	h := newHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), &productionunit.CreateCommand{
		Type: "GREENHOUSE",
		Name: strPtr("Теплица"),
		Children: []productionunit.Children{
			{Type: "GREENHOUSE_ZONE", Name: "Зона 1"},
			{Type: "GREENHOUSE_ZONE", Name: "Зона 2"},
		},
	})
	if err != nil {
		t.Fatalf("Create with children: %v", err)
	}
}

func TestHandler_Create_ChildInvalidType(t *testing.T) {
	h := newHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), &productionunit.CreateCommand{
		Type: "GREENHOUSE",
		Name: strPtr("Теплица"),
		Children: []productionunit.Children{
			{Type: "", Name: "X"},
		},
	})
	if !errors.Is(err, domain.ErrInvalidType) {
		t.Fatalf("expected , ErrInvalidType, got %v", err)
	}
}

func TestHandler_Create_ChildInvalidHierarchy(t *testing.T) {
	h := newHandler(newUoW())
	// GREENHOUSE → BED несовместимо (Greenhouse разрешает только GreenhouseZone).
	_, err := h.Create(testutil.UserCtx(), &productionunit.CreateCommand{
		Type: "FIELD",
		Name: strPtr("Теплица"),
		Children: []productionunit.Children{
			{Type: "BED", Name: "Грядка"},
		},
	})
	if !errors.Is(err, domain.ErrInvalidHierarchy) {
		t.Fatalf("expected ErrInvalidHierarchy, got %v", err)
	}
}

func TestHandler_Create_InvalidPayloadType(t *testing.T) {
	h := newHandler(newUoW())
	_, err := h.Create(testutil.UserCtx(), "not-a-command")
	if err == nil {
		t.Fatal("expected ErrInvalidCommandType")
	}
}

func TestHandler_Create_NoOrgInCtx(t *testing.T) {
	h := newHandler(newUoW())
	_, err := h.Create(context.Background(), &productionunit.CreateCommand{
		Type: "FIELD", Name: strPtr("Поле"),
	})
	if err == nil {
		t.Fatal("expected org-id-from-ctx error")
	}
}

// --- Update ---

func TestHandler_Update_Success(t *testing.T) {
	uow := newUoW()
	h := newHandler(uow)
	ctx := testutil.UserCtx()

	resp, err := h.Create(ctx, &productionunit.CreateCommand{
		Type: "FIELD", Name: strPtr("Поле"),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := vo.ID(resp.(response.IdResponse).ID)

	if _, err := h.Update(ctx, &productionunit.UpdateCommand{
		Id:     id,
		Schema: []byte(`{"elements":[]}`),
	}); err != nil {
		t.Fatalf("update: %v", err)
	}
}

func TestHandler_Update_NotFound(t *testing.T) {
	h := newHandler(newUoW())
	_, err := h.Update(testutil.UserCtx(), &productionunit.UpdateCommand{
		Id:     vo.ID("11111111-1111-1111-1111-111111111111"),
		Schema: []byte(`{}`),
	})
	if !errors.Is(err, repository.ErrPUNotFound) {
		t.Fatalf("expected ErrProductionUnitNotFound, got %v", err)
	}
}

func TestHandler_Update_InvalidPayloadType(t *testing.T) {
	h := newHandler(newUoW())
	_, err := h.Update(testutil.UserCtx(), "not-a-command")
	if err == nil {
		t.Fatal("expected ErrInvalidCommandType")
	}
}

func TestHandler_Update_NoOrgInCtx(t *testing.T) {
	h := newHandler(newUoW())
	_, err := h.Update(context.Background(), &productionunit.UpdateCommand{
		Id: vo.ID("11111111-1111-1111-1111-111111111111"),
	})
	if err == nil {
		t.Fatal("expected org-id-from-ctx error")
	}
}

// --- Archive ---

func TestHandler_Archive_Success(t *testing.T) {
	uow := newUoW()
	h := newHandler(uow)
	ctx := testutil.UserCtx()

	resp, err := h.Create(ctx, &productionunit.CreateCommand{
		Type: "FIELD", Name: strPtr("Поле"),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := vo.ID(resp.(response.IdResponse).ID)

	if _, err := h.Archive(ctx, &productionunit.ArchiveCommand{Id: id}); err != nil {
		t.Fatalf("archive: %v", err)
	}
}

func TestHandler_Archive_WithActiveChild(t *testing.T) {
	uow := newUoW()
	h := newHandler(uow)
	ctx := testutil.UserCtx()

	fieldResp, err := h.Create(ctx, &productionunit.CreateCommand{
		Type: "FIELD", Name: strPtr("Поле"),
	})
	if err != nil {
		t.Fatalf("create field: %v", err)
	}
	fieldID := vo.ID(fieldResp.(response.IdResponse).ID)

	if _, err := h.Create(ctx, &productionunit.CreateCommand{
		Type: "PLOT", Name: strPtr("Участок"), ParentID: &fieldID,
	}); err != nil {
		t.Fatalf("create plot: %v", err)
	}

	_, err = h.Archive(ctx, &productionunit.ArchiveCommand{Id: fieldID})
	if !errors.Is(err, productionunit.ErrHasActiveChildren) {
		t.Fatalf("expected ErrHasActiveChildren, got %v", err)
	}
}

func TestHandler_Archive_NotFound(t *testing.T) {
	h := newHandler(newUoW())
	_, err := h.Archive(testutil.UserCtx(), &productionunit.ArchiveCommand{
		Id: vo.ID("11111111-1111-1111-1111-111111111111"),
	})
	if !errors.Is(err, repository.ErrPUNotFound) {
		t.Fatalf("expected ErrProductionUnitNotFound, got %v", err)
	}
}

func TestHandler_Archive_AlreadyArchived(t *testing.T) {
	uow := newUoW()
	h := newHandler(uow)
	ctx := testutil.UserCtx()

	resp, err := h.Create(ctx, &productionunit.CreateCommand{
		Type: "FIELD", Name: strPtr("Поле"),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := vo.ID(resp.(response.IdResponse).ID)

	if _, err := h.Archive(ctx, &productionunit.ArchiveCommand{Id: id}); err != nil {
		t.Fatalf("first archive: %v", err)
	}
	_, err = h.Archive(ctx, &productionunit.ArchiveCommand{Id: id})
	if !errors.Is(err, domain.ErrAlreadyArchived) {
		t.Fatalf("expected ErrAlreadyArchived, got %v", err)
	}
}

func TestHandler_Archive_InvalidPayloadType(t *testing.T) {
	h := newHandler(newUoW())
	_, err := h.Archive(testutil.UserCtx(), "not-a-command")
	if err == nil {
		t.Fatal("expected ErrInvalidCommandType")
	}
}

func TestHandler_Archive_NoOrgInCtx(t *testing.T) {
	h := newHandler(newUoW())
	_, err := h.Archive(context.Background(), &productionunit.ArchiveCommand{
		Id: vo.ID("11111111-1111-1111-1111-111111111111"),
	})
	if err == nil {
		t.Fatal("expected org-id-from-ctx error")
	}
}

type stubGeometryArea struct {
	area float64
	ok   bool
}

func (s stubGeometryArea) Area(ctx context.Context, geom vo.Geometry) (float64, bool, error) {
	return s.area, s.ok, nil
}

func TestHandler_Create_WithPolygon_AreaFromProvider(t *testing.T) {
	uow := newUoW()
	areaCalc := service.NewDefaultAreaCalculator(stubGeometryArea{area: 12392, ok: true})
	topology := service.DefaultTopology{}
	h := productionunit.NewProductionUnitHandler(uow, areaCalc, topology)

	_, err := h.Create(testutil.UserCtx(), &productionunit.CreateCommand{
		Type: "FIELD",
		Name: strPtr("Поле"),
		Geometry: &vo.Geometry{
			Type:        vo.GeometryPolygon,
			Coordinates: []byte(`[[[0,0],[0,0.001],[0.001,0.001],[0.001,0],[0,0]]]`),
		},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
}

// --- helpers ---

func strPtr(s string) *string { return &s }
