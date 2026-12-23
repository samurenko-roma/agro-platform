//go:build integration

package e2e_test

import (
	"encoding/json"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/testutil/e2e"
	dbtest "github.com/samurenkoroma/agro-platform/internal/testutil/postgres"
)

type puDTO struct {
	ID       string  `json:"id"`
	ParentID *string `json:"parentId"`
	Type     string  `json:"type"`
	Name     string  `json:"name"`
	Code     string  `json:"code"`
	Status   string  `json:"status"`
	Children []puDTO `json:"children"`
}

type idResp struct {
	ID string `json:"id"`
}

func newSpatialClient(t *testing.T, inMemory bool) *e2e.Client {
	t.Helper()
	var c *e2e.Client
	if inMemory {
		c = e2e.NewInMemoryClient(t)
	} else {
		c = e2e.NewClient(t, "all")
	}
	c.SetupOrg(t, "spatial@example.com", "spatial", "secret123", "Пространство-ферма")
	return c
}

func createPU(t *testing.T, c *e2e.Client, body map[string]any) string {
	t.Helper()
	env := c.Command("spatial.pu.create", body)
	if !env.Success {
		t.Fatalf("pu.create(%v): %+v", body, env.Error)
	}
	var d idResp
	json.Unmarshal(env.Data, &d)
	if d.ID == "" {
		t.Fatalf("empty id, data=%s", string(env.Data))
	}
	return d.ID
}

// --- create ---

func TestE2E_PU_Create_Field(t *testing.T) {
	c := newSpatialClient(t, true)
	id := createPU(t, c, map[string]any{"type": "FIELD", "name": "Поле 1"})
	if id == "" {
		t.Fatal("empty id")
	}
}

func TestE2E_PU_Create_BedWithParent(t *testing.T) {
	c := newSpatialClient(t, true)
	fieldID := createPU(t, c, map[string]any{"type": "PLOT", "name": "Поле 1"})
	bedID := createPU(t, c, map[string]any{
		"type": "BED", "name": "Грядка 1", "parentId": fieldID,
	})
	if bedID == "" {
		t.Fatal("empty bed id")
	}
}

func TestE2E_PU_Create_WithArea_Hectare(t *testing.T) {
	c := newSpatialClient(t, true)
	createPU(t, c, map[string]any{
		"type": "FIELD", "name": "Га",
		"area": map[string]any{"value": 1.5, "unit": "HECTARE"},
	})
}

func TestE2E_PU_Create_WithCapabilities(t *testing.T) {
	c := newSpatialClient(t, true)
	createPU(t, c, map[string]any{
		"type": "GREENHOUSE", "name": "Теплица",
		"capabilities": []string{"soil", "irrigation", "automation"},
	})
}

func TestE2E_PU_Create_InvalidType(t *testing.T) {
	c := newSpatialClient(t, true)
	env := c.Command("spatial.pu.create", map[string]any{"type": "CASTLE", "name": "X"})
	if env.Success {
		t.Fatal("expected validation error for invalid type")
	}
}

func TestE2E_PU_Create_MissingType(t *testing.T) {
	c := newSpatialClient(t, true)
	env := c.Command("spatial.pu.create", map[string]any{"name": "X"})
	if env.Success {
		t.Fatal("expected validation error for missing type")
	}
}

func TestE2E_PU_Create_WithChildren(t *testing.T) {
	c := newSpatialClient(t, true)
	createPU(t, c, map[string]any{
		"type": "GREENHOUSE", "name": "Теплица",
		"children": []map[string]any{
			{"type": "BED", "name": "Грядка 1"},
			{"type": "BED", "name": "Грядка 2"},
		},
	})
}

// --- list / one ---

func TestE2E_PU_List_Empty(t *testing.T) {
	c := newSpatialClient(t, false)
	env := c.Query("spatial.pu.list", nil)
	if !env.Success {
		t.Fatalf("pu.list: %+v", env.Error)
	}
	var roots []puDTO
	json.Unmarshal(env.Data, &roots)
	if len(roots) != 0 {
		t.Errorf("expected 0, got %d", len(roots))
	}
}

func TestE2E_PU_List_Tree(t *testing.T) {
	c := newSpatialClient(t, false)
	fieldID := createPU(t, c, map[string]any{"type": "PLOT", "name": "Поле"})
	createPU(t, c, map[string]any{"type": "BED", "name": "Грядка", "parentId": fieldID})

	env := c.Query("spatial.pu.list", nil)
	var roots []puDTO
	json.Unmarshal(env.Data, &roots)
	if len(roots) != 1 {
		t.Fatalf("expected 1 root, got %d", len(roots))
	}
	if len(roots[0].Children) != 1 {
		t.Errorf("expected 1 child, got %d", len(roots[0].Children))
	}
}

func TestE2E_PU_One_ReturnsSubtree(t *testing.T) {
	c := newSpatialClient(t, false)
	fieldID := createPU(t, c, map[string]any{"type": "PLOT", "name": "Поле"})
	createPU(t, c, map[string]any{"type": "BED", "name": "Грядка", "parentId": fieldID})

	env := c.Query("spatial.pu.one", map[string]any{"id": fieldID})
	if !env.Success {
		t.Fatalf("pu.one: %+v", env.Error)
	}
	var d puDTO
	json.Unmarshal(env.Data, &d)
	if d.ID != fieldID || len(d.Children) != 1 {
		t.Errorf("unexpected detail: %+v", d)
	}
}

func TestE2E_PU_One_NotFound(t *testing.T) {
	c := newSpatialClient(t, false)
	env := c.Query("spatial.pu.one", map[string]any{
		"id": "11111111-1111-1111-1111-111111111111",
	})
	if env.Success {
		t.Fatal("expected not found")
	}
}

// --- update / archive ---

func TestE2E_PU_Update_Schema(t *testing.T) {
	c := newSpatialClient(t, true)
	id := createPU(t, c, map[string]any{"type": "FIELD", "name": "Поле"})

	env := c.Command("spatial.pu.update", map[string]any{
		"id":     id,
		"schema": map[string]any{"elements": []any{}},
	})
	if !env.Success {
		t.Fatalf("pu.update: %+v", env.Error)
	}
}

func TestE2E_PU_Archive_Success(t *testing.T) {
	c := newSpatialClient(t, true)
	id := createPU(t, c, map[string]any{"type": "FIELD", "name": "Поле"})

	env := c.Command("spatial.pu.archive", map[string]any{"id": id})
	if !env.Success {
		t.Fatalf("pu.archive: %+v", env.Error)
	}
}

func TestE2E_PU_Archive_NotFound(t *testing.T) {
	c := newSpatialClient(t, true)
	env := c.Command("spatial.pu.archive", map[string]any{
		"id": "11111111-1111-1111-1111-111111111111",
	})
	if env.Success {
		t.Fatal("expected 404 error for missing node")
	}
}

func TestE2E_PU_Archive_WithActiveChildren(t *testing.T) {
	c := newSpatialClient(t, true)
	fieldID := createPU(t, c, map[string]any{"type": "PLOT", "name": "Поле"})
	createPU(t, c, map[string]any{"type": "BED", "name": "Грядка", "parentId": fieldID})

	env := c.Command("spatial.pu.archive", map[string]any{"id": fieldID})
	if env.Success {
		t.Fatal("expected 409 conflict for active children")
	}
}

// --- isolation (одна БД, две организации) ---

// setupTwoOrgsSpatial создаёт одну БД и два клиента в разных организациях.
func setupTwoOrgsSpatial(t *testing.T) (orgA, orgB *e2e.Client, unitA string) {
	t.Helper()
	db := dbtest.NewTestDB(t, "all")

	orgA = e2e.NewClientWithDB(t, db)
	orgA.SetupOrg(t, "sp-a@example.com", "sp-a", "secret123", "Spatial A")
	unitA = createPU(t, orgA, map[string]any{"type": "FIELD", "name": "Поле A"})

	orgB = e2e.NewClientWithDB(t, db)
	orgB.SetupOrg(t, "sp-b@example.com", "sp-b", "secret123", "Spatial B")

	return orgA, orgB, unitA
}

func TestE2E_PU_Isolation_One_Foreign(t *testing.T) {
	_, orgB, unitA := setupTwoOrgsSpatial(t)

	env := orgB.Query("spatial.pu.one", map[string]any{"id": unitA})
	if env.Success {
		t.Fatalf("org B must not read org A's unit, got data=%s", string(env.Data))
	}
}

func TestE2E_PU_Isolation_List_DoesNotContainForeign(t *testing.T) {
	orgA, orgB, unitA := setupTwoOrgsSpatial(t)

	// org A видит свой корень
	var rootsA []puDTO
	envA := orgA.Query("spatial.pu.list", nil)
	if !envA.Success {
		t.Fatalf("orgA list: %+v", envA.Error)
	}
	json.Unmarshal(envA.Data, &rootsA)
	if len(rootsA) != 1 || rootsA[0].ID != unitA {
		t.Fatalf("orgA: expected own root %s, got %+v", unitA, rootsA)
	}

	// org B не видит чужой корень
	var rootsB []puDTO
	envB := orgB.Query("spatial.pu.list", nil)
	if !envB.Success {
		t.Fatalf("orgB list: %+v", envB.Error)
	}
	json.Unmarshal(envB.Data, &rootsB)
	if len(rootsB) != 0 {
		t.Errorf("orgB: expected 0 roots, got %d: %+v", len(rootsB), rootsB)
	}
}

func TestE2E_PU_Isolation_Update_Foreign(t *testing.T) {
	_, orgB, unitA := setupTwoOrgsSpatial(t)

	env := orgB.Command("spatial.pu.update", map[string]any{
		"id":     unitA,
		"schema": map[string]any{"elements": []any{}},
	})
	if env.Success {
		t.Fatal("org B must not update org A's unit")
	}
}

func TestE2E_PU_Isolation_Archive_Foreign(t *testing.T) {
	_, orgB, unitA := setupTwoOrgsSpatial(t)

	env := orgB.Command("spatial.pu.archive", map[string]any{"id": unitA})
	if env.Success {
		t.Fatal("org B must not archive org A's unit")
	}
}

func TestE2E_PU_Isolation_CreateChild_UnderForeignParent(t *testing.T) {
	_, orgB, unitA := setupTwoOrgsSpatial(t)

	env := orgB.Command("spatial.pu.create", map[string]any{
		"type":     "PLOT",
		"name":     "Чужой участок",
		"parentId": unitA,
	})
	if env.Success {
		t.Fatal("org B must not attach child to org A's unit")
	}
}
