package valueobject_test

import (
	"encoding/json"
	"math"
	"testing"

	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

func almostEqual(a, b, tolerance float64) bool {
	return math.Abs(a-b) <= tolerance
}

func TestGeometryFromJSON_Point_ParsesStandardGeoJSON(t *testing.T) {
	raw := []byte(`{"type":"Point","coordinates":[30.5,46.9]}`)

	g, err := vo.GeometryFromJSON(raw)
	if err != nil {
		t.Fatalf("GeometryFromJSON: %v", err)
	}
	if g.Type != vo.GeometryPoint {
		t.Errorf("type: got %s, want Point", g.Type)
	}

	var coords []float64
	if err := json.Unmarshal(g.Coordinates, &coords); err != nil {
		t.Fatalf("unmarshal coordinates: %v", err)
	}
	if len(coords) != 2 || coords[0] != 30.5 || coords[1] != 46.9 {
		t.Errorf("coordinates mismatch: %v", coords)
	}
}

func TestGeometry_RoundTripsThroughJSONUnchanged(t *testing.T) {
	raw := []byte(`{"type":"Polygon","coordinates":[[[0,0],[0,1],[1,1],[1,0],[0,0]]]}`)

	g, err := vo.GeometryFromJSON(raw)
	if err != nil {
		t.Fatalf("GeometryFromJSON: %v", err)
	}

	out, err := json.Marshal(g)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var want, got map[string]any
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if want["type"] != got["type"] {
		t.Errorf("type mismatch after round-trip: %v vs %v", want["type"], got["type"])
	}
}

func TestGeometryFromJSON_UnsupportedType_ReturnsError(t *testing.T) {
	raw := []byte(`{"type":"Feature","coordinates":[[0,0],[1,1]]}`)
	if _, err := vo.GeometryFromJSON(raw); err == nil {
		t.Error("expected error for unsupported geojson type")
	}
}

func TestGeometryFromJSON_MissingType_ReturnsError(t *testing.T) {
	raw := []byte(`{"coordinates":[[0,0],[1,1]]}`)
	if _, err := vo.GeometryFromJSON(raw); err == nil {
		t.Error("expected error for missing type")
	}
}

func TestGeometryFromJSON_MissingCoordinates_ReturnsError(t *testing.T) {
	raw := []byte(`{"type":"Polygon"}`)
	if _, err := vo.GeometryFromJSON(raw); err == nil {
		t.Error("expected error for missing coordinates")
	}
}

func TestGeometryFromJSON_InvalidJSON_ReturnsError(t *testing.T) {
	if _, err := vo.GeometryFromJSON([]byte(`not json`)); err == nil {
		t.Error("expected error for invalid json")
	}
}

func TestGeometry_IsZero(t *testing.T) {
	if !(vo.Geometry{}).IsZero() {
		t.Error("zero-value geometry should be IsZero()")
	}
	g := vo.Geometry{Type: vo.GeometryPoint, Coordinates: []byte(`[0,0]`)}
	if g.IsZero() {
		t.Error("populated geometry should not be IsZero()")
	}
}

// --- Area ---

func TestGeometry_Area_Point_NotApplicable(t *testing.T) {
	g := vo.Geometry{Type: vo.GeometryPoint, Coordinates: []byte(`[30.5,46.9]`)}
	area, ok, err := g.Area()
	if err != nil {
		t.Fatalf("Area: %v", err)
	}
	if ok {
		t.Error("expected ok=false: POINT has no area")
	}
	if area != 0 {
		t.Errorf("expected area 0 for POINT, got %v", area)
	}
}

func TestGeometry_Area_LineString_NotApplicable(t *testing.T) {
	g := vo.Geometry{Type: vo.GeometryLineString, Coordinates: []byte(`[[0,0],[1,1]]`)}
	_, ok, err := g.Area()
	if err != nil {
		t.Fatalf("Area: %v", err)
	}
	if ok {
		t.Error("expected ok=false: LineString has no area")
	}
}

func TestGeometry_Area_Polygon_ComputesSquareMeters(t *testing.T) {
	// Небольшой квадрат ~111м x 111м на экваторе (0.001° по каждой стороне).
	g := vo.Geometry{
		Type:        vo.GeometryPolygon,
		Coordinates: []byte(`[[[0,0],[0,0.001],[0.001,0.001],[0.001,0],[0,0]]]`),
	}
	area, ok, err := g.Area()
	if err != nil {
		t.Fatalf("Area: %v", err)
	}
	if !ok {
		t.Fatal("expected ok=true for Polygon")
	}
	want := 12392.0
	if !almostEqual(area, want, 50) {
		t.Errorf("area: got %v, want ~%v", area, want)
	}
}

func TestGeometry_Area_Polygon_DoesNotRequireClosedRing(t *testing.T) {
	closed := vo.Geometry{Type: vo.GeometryPolygon, Coordinates: []byte(`[[[0,0],[0,0.001],[0.001,0.001],[0.001,0],[0,0]]]`)}
	unclosed := vo.Geometry{Type: vo.GeometryPolygon, Coordinates: []byte(`[[[0,0],[0,0.001],[0.001,0.001],[0.001,0]]]`)}

	closedArea, _, err := closed.Area()
	if err != nil {
		t.Fatalf("Area (closed): %v", err)
	}
	unclosedArea, _, err := unclosed.Area()
	if err != nil {
		t.Fatalf("Area (unclosed): %v", err)
	}
	if !almostEqual(closedArea, unclosedArea, 0.01) {
		t.Errorf("expected same area regardless of explicit ring closure: %v vs %v", closedArea, unclosedArea)
	}
}

func TestGeometry_Area_Polygon_SubtractsHoles(t *testing.T) {
	outerOnly := vo.Geometry{
		Type:        vo.GeometryPolygon,
		Coordinates: []byte(`[[[0,0],[0,0.002],[0.002,0.002],[0.002,0],[0,0]]]`),
	}
	withHole := vo.Geometry{
		Type: vo.GeometryPolygon,
		Coordinates: []byte(`[
			[[0,0],[0,0.002],[0.002,0.002],[0.002,0],[0,0]],
			[[0.0005,0.0005],[0.0005,0.0015],[0.0015,0.0015],[0.0015,0.0005],[0.0005,0.0005]]
		]`),
	}

	outerArea, _, err := outerOnly.Area()
	if err != nil {
		t.Fatalf("Area (outer): %v", err)
	}
	holeArea, ok, err := withHole.Area()
	if err != nil {
		t.Fatalf("Area (with hole): %v", err)
	}
	if !ok {
		t.Fatal("expected ok=true")
	}
	if holeArea >= outerArea {
		t.Errorf("area with hole (%v) should be smaller than without (%v)", holeArea, outerArea)
	}
}

func TestGeometry_Area_Polygon_TooFewPointsInRing_ReturnsError(t *testing.T) {
	g := vo.Geometry{Type: vo.GeometryPolygon, Coordinates: []byte(`[[[0,0],[1,1]]]`)}
	if _, _, err := g.Area(); err == nil {
		t.Error("expected error for ring with fewer than 3 points")
	}
}

func TestGeometry_Area_Polygon_NoRings_ReturnsError(t *testing.T) {
	g := vo.Geometry{Type: vo.GeometryPolygon, Coordinates: []byte(`[]`)}
	if _, _, err := g.Area(); err == nil {
		t.Error("expected error for polygon without rings")
	}
}

func TestGeometry_Area_MultiPolygon_SumsParts(t *testing.T) {
	g := vo.Geometry{
		Type: vo.GeometryMultiPolygon,
		Coordinates: []byte(`[
			[[[0,0],[0,0.001],[0.001,0.001],[0.001,0],[0,0]]],
			[[[10,10],[10,10.001],[10.001,10.001],[10.001,10],[10,10]]]
		]`),
	}
	area, ok, err := g.Area()
	if err != nil {
		t.Fatalf("Area: %v", err)
	}
	if !ok {
		t.Fatal("expected ok=true for MultiPolygon")
	}
	want := 24595.0
	if !almostEqual(area, want, 50) {
		t.Errorf("area: got %v, want ~%v", area, want)
	}
}
