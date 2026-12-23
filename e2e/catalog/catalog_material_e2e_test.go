//go:build integration

package catalog_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/testutil/e2e"
)

type materialListItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Brand    string `json:"brand"`
	Category string `json:"category"`
}

type materialDetail struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Brand    string `json:"brand"`
	Category string `json:"category"`
}

func newMaterialClient(t *testing.T, inMemory bool) *e2e.Client {
	t.Helper()
	var c *e2e.Client
	if inMemory {
		c = e2e.NewInMemoryClient(t)
	} else {
		c = e2e.NewClient(t, "all")
	}
	c.SetupOrg(t, "material@example.com", "material", "secret123", "Material-ферма")
	return c
}

// createFertilizerMaterial — валидный FertilizerProfile: form + unit.
func createFertilizerMaterial(t *testing.T, c *e2e.Client, name string) string {
	t.Helper()
	env := c.Command("catalog.material.create", map[string]any{
		"type": "FERTILIZER",
		"name": name,
		"profile": map[string]any{
			"form": "GRANULAR",
			"unit": "KG",
		},
	})
	if !env.Success {
		t.Fatalf("material.create(%s): %+v", name, env.Error)
	}
	var d idResp
	json.Unmarshal(env.Data, &d)
	if d.ID == "" {
		t.Fatalf("empty material id, data=%s", string(env.Data))
	}
	return d.ID
}

// --- create ---

func TestE2E_Material_Create_Fertilizer(t *testing.T) {
	c := newMaterialClient(t, true)
	id := createFertilizerMaterial(t, c, "Аммофос")
	if id == "" {
		t.Fatal("empty id")
	}
}

func TestE2E_Material_Create_Pesticide(t *testing.T) {
	c := newMaterialClient(t, true)
	env := c.Command("catalog.material.create", map[string]any{
		"type": "PESTICIDE",
		"name": "Фитоспорин",
		"profile": map[string]any{
			"activeIngredient": "Bacillus subtilis",
			"unit":             "L",
		},
	})
	if !env.Success {
		t.Fatalf("create pesticide: %+v", env.Error)
	}
}

func TestE2E_Material_Create_MissingType(t *testing.T) {
	c := newMaterialClient(t, true)
	env := c.Command("catalog.material.create", map[string]any{
		"name": "X", "profile": map[string]any{"form": "GRANULAR", "unit": "KG"},
	})
	if env.Success {
		t.Fatal("expected validation error for missing type")
	}
}

func TestE2E_Material_Create_MissingName(t *testing.T) {
	c := newMaterialClient(t, true)
	env := c.Command("catalog.material.create", map[string]any{
		"type": "FERTILIZER", "profile": map[string]any{"form": "GRANULAR", "unit": "KG"},
	})
	if env.Success {
		t.Fatal("expected validation error for missing name")
	}
}

func TestE2E_Material_Create_MissingProfile(t *testing.T) {
	c := newMaterialClient(t, true)
	env := c.Command("catalog.material.create", map[string]any{
		"type": "FERTILIZER", "name": "X",
	})
	if env.Success {
		t.Fatal("expected validation error for missing profile")
	}
}

func TestE2E_Material_Create_InvalidProfile_MissingForm(t *testing.T) {
	c := newMaterialClient(t, true)
	env := c.Command("catalog.material.create", map[string]any{
		"type": "FERTILIZER", "name": "X",
		"profile": map[string]any{"unit": "KG"},
	})
	if env.Success {
		t.Fatal("expected validation error: form required")
	}
}

func TestE2E_Material_Create_InvalidProfile_MissingUnit(t *testing.T) {
	c := newMaterialClient(t, true)
	env := c.Command("catalog.material.create", map[string]any{
		"type": "FERTILIZER", "name": "X",
		"profile": map[string]any{"form": "GRANULAR"},
	})
	if env.Success {
		t.Fatal("expected validation error: unit required")
	}
}

func TestE2E_Material_Create_InvalidType(t *testing.T) {
	c := newMaterialClient(t, true)
	env := c.Command("catalog.material.create", map[string]any{
		"type": "BOGUS", "name": "X",
		"profile": map[string]any{"form": "GRANULAR", "unit": "KG"},
	})
	if env.Success {
		t.Fatal("expected validation error for invalid type")
	}
}

// --- list / one ---

func TestE2E_Material_List_Empty(t *testing.T) {
	c := newMaterialClient(t, false)
	env := c.Query("catalog.materials.list", map[string]any{})
	if !env.Success {
		t.Fatalf("list: %+v", env.Error)
	}
	var items []materialListItem
	json.Unmarshal(env.Data, &items)
	if len(items) != 0 {
		t.Errorf("expected 0, got %d", len(items))
	}
}

func TestE2E_Material_List_AfterCreate(t *testing.T) {
	c := newMaterialClient(t, false)
	createFertilizerMaterial(t, c, "Аммофос")

	env := c.Query("catalog.materials.list", map[string]any{})
	var items []materialListItem
	json.Unmarshal(env.Data, &items)
	if len(items) != 1 {
		t.Fatalf("expected 1, got %d", len(items))
	}
	if items[0].Name != "Аммофос" || items[0].Type != "FERTILIZER" {
		t.Errorf("unexpected item: %+v", items[0])
	}
}

func TestE2E_Material_One(t *testing.T) {
	c := newMaterialClient(t, false)
	id := createFertilizerMaterial(t, c, "Аммофос")

	env := c.Query("catalog.material.one", map[string]any{"id": id})
	if !env.Success {
		t.Fatalf("one: %+v", env.Error)
	}
	var d materialDetail
	json.Unmarshal(env.Data, &d)
	if d.ID != id || d.Name != "Аммофос" || d.Type != "FERTILIZER" {
		t.Errorf("unexpected detail: %+v", d)
	}
}

func TestE2E_Material_One_NotFound(t *testing.T) {
	c := newMaterialClient(t, false)
	env := c.Query("catalog.material.one", map[string]any{
		"id": "11111111-1111-1111-1111-111111111111",
	})
	if env.Success {
		t.Fatal("expected not found")
	}
}

// --- update ---

func TestE2E_Material_Update_NameAndBrand(t *testing.T) {
	c := newMaterialClient(t, false)
	id := createFertilizerMaterial(t, c, "Аммофос")

	env := c.Command("catalog.material.update", map[string]any{
		"id":    id,
		"name":  "Аммофос 12-52",
		"brand": "Acme",
	})
	if !env.Success {
		t.Fatalf("update: %+v", env.Error)
	}

	var d materialDetail
	json.Unmarshal(c.Query("catalog.material.one", map[string]any{"id": id}).Data, &d)
	if d.Name != "Аммофос 12-52" {
		t.Errorf("name: got %q", d.Name)
	}
	if d.Brand != "Acme" {
		t.Errorf("brand: got %q", d.Brand)
	}
}

func TestE2E_Material_Update_MissingID(t *testing.T) {
	c := newMaterialClient(t, true)
	env := c.Command("catalog.material.update", map[string]any{"name": "X"})
	if env.Success {
		t.Fatal("expected validation error for missing id")
	}
}

// --- archive ---

func TestE2E_Material_Archive(t *testing.T) {
	c := newMaterialClient(t, true)
	id := createFertilizerMaterial(t, c, "Аммофос")

	env := c.Command("catalog.material.archive", map[string]any{"id": id})
	if !env.Success {
		t.Fatalf("archive: %+v", env.Error)
	}
}

func TestE2E_Material_Archive_MissingID(t *testing.T) {
	c := newMaterialClient(t, true)
	env := c.Command("catalog.material.archive", map[string]any{})
	if env.Success {
		t.Fatal("expected validation error for missing id")
	}
}

// --- security ---

func TestE2E_Material_Unauthorized(t *testing.T) {
	c := e2e.NewClient(t, "all")
	status, env := c.PostWithoutAuth("/api/commands/catalog.material.create", map[string]any{
		"type": "FERTILIZER", "name": "X",
		"profile": map[string]any{"form": "GRANULAR", "unit": "KG"},
	})
	if status != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", status)
	}
	if env.Success {
		t.Error("expected success=false")
	}
}
