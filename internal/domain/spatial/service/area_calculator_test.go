package service_test

import (
	"context"
	"math"
	"testing"

	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	pu "github.com/samurenkoroma/agro-platform/internal/domain/spatial/aggregate/production_unit"
	"github.com/samurenkoroma/agro-platform/internal/domain/spatial/service"
)

type mockGeometryArea struct {
	area float64
	ok   bool
	err  error
}

func (m mockGeometryArea) Area(ctx context.Context, geom vo.Geometry) (float64, bool, error) {
	return m.area, m.ok, m.err
}

func newUnit(unitType pu.ProductionUnitType) *pu.ProductionUnit {
	name := "test"
	return pu.New(vo.NewID(), nil, unitType, "CODE01", &name, 1)
}

const areaEps = 1e-9

func assertArea(t *testing.T, got, want float64, ok, wantOk bool) {
	t.Helper()
	if ok != wantOk {
		t.Fatalf("ok: got %v, want %v", ok, wantOk)
	}
	if math.Abs(got-want) > areaEps {
		t.Errorf("area: got %v, want %v (±%v)", got, want, areaEps)
	}
}

func TestCalculate_Polygon_UsesGeometryProvider(t *testing.T) {
	calc := service.NewDefaultAreaCalculator(mockGeometryArea{area: 12345, ok: true})
	unit := newUnit(pu.Field)
	unit.Geometry = vo.Geometry{Type: vo.GeometryPolygon, Coordinates: []byte(`[]`)}

	area, ok, err := calc.Calculate(context.Background(), unit)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok || area != 12345 {
		t.Errorf("got area=%v ok=%v, want 12345 true", area, ok)
	}
}

func TestCalculate_Polygon_ProviderNotOk_FallbackToDimensions(t *testing.T) {
	calc := service.NewDefaultAreaCalculator(mockGeometryArea{ok: false})
	unit := newUnit(pu.Field)
	unit.Geometry = vo.Geometry{Type: vo.GeometryPolygon, Coordinates: []byte(`[]`)}
	w, l := 10.0, 5.0
	unit.AddDimensions(&pu.Dimensions{Width: &w, Length: &l})

	area, ok, err := calc.Calculate(context.Background(), unit)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertArea(t, area, 50, ok, true)
}

func TestCalculate_DimensionsOnly(t *testing.T) {
	calc := service.NewDefaultAreaCalculator(mockGeometryArea{ok: false})
	unit := newUnit(pu.Bed)
	w, l := 3.0, 0.8
	unit.AddDimensions(&pu.Dimensions{Width: &w, Length: &l})

	area, ok, err := calc.Calculate(context.Background(), unit)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertArea(t, area, 2.4, ok, true)
}

func TestCalculate_NonAreaBearingType_ReturnsNotOk(t *testing.T) {
	calc := service.NewDefaultAreaCalculator(mockGeometryArea{area: 999, ok: true})
	unit := newUnit(pu.Slot)
	unit.Geometry = vo.Geometry{Type: vo.GeometryPolygon, Coordinates: []byte(`[]`)}
	w, l := 10.0, 10.0
	unit.AddDimensions(&pu.Dimensions{Width: &w, Length: &l})

	area, ok, err := calc.Calculate(context.Background(), unit)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok || area != 0 {
		t.Errorf("got area=%v ok=%v, want 0 false (SLOT не площадной)", area, ok)
	}
}

func TestCalculate_NoData_ReturnsNotOk(t *testing.T) {
	calc := service.NewDefaultAreaCalculator(mockGeometryArea{ok: false})
	unit := newUnit(pu.Field)

	area, ok, err := calc.Calculate(context.Background(), unit)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok || area != 0 {
		t.Errorf("got area=%v ok=%v, want 0 false", area, ok)
	}
}

func TestCalculate_NegativeDimensions_ReturnsNotOk(t *testing.T) {
	calc := service.NewDefaultAreaCalculator(mockGeometryArea{ok: false})
	unit := newUnit(pu.Bed)
	w, l := -3.0, 0.8
	unit.AddDimensions(&pu.Dimensions{Width: &w, Length: &l})

	_, ok, err := calc.Calculate(context.Background(), unit)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Error("negative dimensions should not produce area")
	}
}
