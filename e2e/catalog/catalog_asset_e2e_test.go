//go:build integration

package catalog_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/testutil/e2e"
)

type assetListItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Brand    string `json:"brand"`
	Category string `json:"category"`
}

type assetDetail struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Brand    string `json:"brand"`
	Category string `json:"category"`
}

func newAssetClient(t *testing.T, inMemory bool) *e2e.Client {
	t.Helper()
	var c *e2e.Client
	if inMemory {
		c = e2e.NewInMemoryClient(t)
	} else {
		c = e2e.NewClient(t, "all")
	}
	c.SetupOrg(t, "asset@example.com", "asset", "secret123", "Asset-ферма")
	return c
}

func createEquipmentAsset(t *testing.T, c *e2e.Client, name string) string {
	t.Helper()
	env := c.Command("catalog.asset.create", map[string]any{
		"type": "EQUIPMENT",
		"name": name,
		"profile": map[string]any{
			"equipmentType": "TRACTOR",
		},
	})
	if !env.Success {
		t.Fatalf("asset.create(%s): %+v", name, env.Error)
	}
	var d idResp
	json.Unmarshal(env.Data, &d)
	if d.ID == "" {
		t.Fatalf("empty asset id, data=%s", string(env.Data))
	}
	return d.ID
}

// --- create ---

func TestE2E_Asset_Create_Equipment(t *testing.T) {
	c := newAssetClient(t, true)
	id := createEquipmentAsset(t, c, "Трактор")
	if id == "" {
		t.Fatal("empty id")
	}
}

func TestE2E_Asset_Create_Machinery(t *testing.T) {
	c := newAssetClient(t, true)
	env := c.Command("catalog.asset.create", map[string]any{
		"type":    "MACHINERY",
		"name":    "Комбайн",
		"profile": map[string]any{"machineryType": "HARVESTER"},
	})
	if !env.Success {
		t.Fatalf("create machinery: %+v", env.Error)
	}
}

func TestE2E_Asset_Create_MissingType(t *testing.T) {
	c := newAssetClient(t, true)
	env := c.Command("catalog.asset.create", map[string]any{
		"name": "X", "profile": map[string]any{"equipmentType": "TRACTOR"},
	})
	if env.Success {
		t.Fatal("expected validation error for missing type")
	}
}

func TestE2E_Asset_Create_MissingName(t *testing.T) {
	c := newAssetClient(t, true)
	env := c.Command("catalog.asset.create", map[string]any{
		"type": "EQUIPMENT", "profile": map[string]any{"equipmentType": "TRACTOR"},
	})
	if env.Success {
		t.Fatal("expected validation error for missing name")
	}
}

func TestE2E_Asset_Create_MissingProfile(t *testing.T) {
	c := newAssetClient(t, true)
	env := c.Command("catalog.asset.create", map[string]any{
		"type": "EQUIPMENT", "name": "Трактор",
	})
	if env.Success {
		t.Fatal("expected validation error for missing profile")
	}
}

func TestE2E_Asset_Create_InvalidProfile_MissingEquipmentType(t *testing.T) {
	c := newAssetClient(t, true)
	env := c.Command("catalog.asset.create", map[string]any{
		"type": "EQUIPMENT", "name": "Трактор",
		"profile": map[string]any{},
	})
	if env.Success {
		t.Fatal("expected validation error: equipmentType required")
	}
}

func TestE2E_Asset_Create_InvalidType(t *testing.T) {
	c := newAssetClient(t, true)
	env := c.Command("catalog.asset.create", map[string]any{
		"type": "BOGUS", "name": "X",
		"profile": map[string]any{"equipmentType": "TRACTOR"},
	})
	if env.Success {
		t.Fatal("expected validation error for invalid type")
	}
}

// --- list / one ---

func TestE2E_Asset_List_Empty(t *testing.T) {
	c := newAssetClient(t, false)
	env := c.Query("catalog.assets.list", map[string]any{})
	if !env.Success {
		t.Fatalf("list: %+v", env.Error)
	}
	var items []assetListItem
	json.Unmarshal(env.Data, &items)
	if len(items) != 0 {
		t.Errorf("expected 0, got %d", len(items))
	}
}

func TestE2E_Asset_List_AfterCreate(t *testing.T) {
	c := newAssetClient(t, false)
	createEquipmentAsset(t, c, "Трактор")

	env := c.Query("catalog.assets.list", map[string]any{})
	var items []assetListItem
	json.Unmarshal(env.Data, &items)
	if len(items) != 1 {
		t.Fatalf("expected 1, got %d", len(items))
	}
	if items[0].Name != "Трактор" || items[0].Type != "EQUIPMENT" {
		t.Errorf("unexpected item: %+v", items[0])
	}
}

func TestE2E_Asset_One(t *testing.T) {
	c := newAssetClient(t, false)
	id := createEquipmentAsset(t, c, "Трактор")

	env := c.Query("catalog.asset.one", map[string]any{"id": id})
	if !env.Success {
		t.Fatalf("one: %+v", env.Error)
	}
	var d assetDetail
	json.Unmarshal(env.Data, &d)
	if d.ID != id || d.Name != "Трактор" || d.Type != "EQUIPMENT" {
		t.Errorf("unexpected detail: %+v", d)
	}
}

func TestE2E_Asset_One_NotFound(t *testing.T) {
	c := newAssetClient(t, false)
	env := c.Query("catalog.asset.one", map[string]any{
		"id": "11111111-1111-1111-1111-111111111111",
	})
	if env.Success {
		t.Fatal("expected not found")
	}
}

// --- update ---

func TestE2E_Asset_Update_NameAndBrand(t *testing.T) {
	c := newAssetClient(t, false)
	id := createEquipmentAsset(t, c, "Трактор")

	env := c.Command("catalog.asset.update", map[string]any{
		"id":    id,
		"name":  "Трактор МТЗ",
		"brand": "МТЗ",
	})
	if !env.Success {
		t.Fatalf("update: %+v", env.Error)
	}

	var d assetDetail
	json.Unmarshal(c.Query("catalog.asset.one", map[string]any{"id": id}).Data, &d)
	if d.Name != "Трактор МТЗ" {
		t.Errorf("name: got %q", d.Name)
	}
	if d.Brand != "МТЗ" {
		t.Errorf("brand: got %q", d.Brand)
	}
}

func TestE2E_Asset_Update_MissingID(t *testing.T) {
	c := newAssetClient(t, true)
	env := c.Command("catalog.asset.update", map[string]any{"name": "X"})
	if env.Success {
		t.Fatal("expected validation error for missing id")
	}
}

// --- archive ---

func TestE2E_Asset_Archive(t *testing.T) {
	c := newAssetClient(t, true)
	id := createEquipmentAsset(t, c, "Трактор")

	env := c.Command("catalog.asset.archive", map[string]any{"id": id})
	if !env.Success {
		t.Fatalf("archive: %+v", env.Error)
	}
}

func TestE2E_Asset_Archive_MissingID(t *testing.T) {
	c := newAssetClient(t, true)
	env := c.Command("catalog.asset.archive", map[string]any{})
	if env.Success {
		t.Fatal("expected validation error for missing id")
	}
}

// --- security ---

func TestE2E_Asset_Unauthorized(t *testing.T) {
	c := e2e.NewClient(t, "all")
	status, env := c.PostWithoutAuth("/api/commands/catalog.asset.create", map[string]any{
		"type": "EQUIPMENT", "name": "X",
		"profile": map[string]any{"equipmentType": "TRACTOR"},
	})
	if status != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", status)
	}
	if env.Success {
		t.Error("expected success=false")
	}
}
