//go:build integration

package catalog_test

import (
	"encoding/json"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/testutil/e2e"
)

type idResp struct {
	ID string `json:"id"`
}

type cultivatedListItem struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Kind          string `json:"kind"`
	Category      string `json:"category"`
	Family        string `json:"family"`
	VariantsCount int    `json:"variantsCount"`
}

type cultivatedDetail struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Category string `json:"category"`
	Family   string `json:"family"`
	Variants []struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		VariantType string `json:"variantType"`
	} `json:"variants"`
}

type variantListItem struct {
	ID               string `json:"id"`
	CultivatedItemID string `json:"cultivatedItemId"`
	Name             string `json:"name"`
	VariantType      string `json:"variantType"`
	ItemName         string `json:"itemName"`
}

type variantDetail struct {
	ID               string `json:"id"`
	CultivatedItemID string `json:"cultivatedItemId"`
	Name             string `json:"name"`
	VariantType      string `json:"variantType"`
	Breeder          string `json:"breeder"`
}

func newCatalogClient(t *testing.T) *e2e.Client {
	t.Helper()
	c := e2e.NewClient(t, "all")
	c.SetupOrg(t, "catalog@example.com", "catalog", "secret123", "Каталог-ферма")
	return c
}

// createPlantItem создаёт PLANT с минимальным валидным growingProfile.
func createPlantItem(t *testing.T, c *e2e.Client, name string) string {
	t.Helper()
	env := c.Command("catalog.cultivated.create_item", map[string]any{
		"name":     name,
		"kind":     "PLANT",
		"category": "VEGETABLE",
		"family":   "Amaryllidaceae",
	})
	if !env.Success {
		t.Fatalf("create_item(%s): %+v", name, env.Error)
	}
	var d idResp
	json.Unmarshal(env.Data, &d)
	if d.ID == "" {
		t.Fatalf("empty id, data=%s", string(env.Data))
	}
	return d.ID
}

// --- create_item ---

func TestE2E_Cultivated_CreateItem_Plant(t *testing.T) {
	c := newCatalogClient(t)
	id := createPlantItem(t, c, "Чичевица")
	if id == "" {
		t.Fatal("empty id")
	}
}

func TestE2E_Cultivated_CreateItem_Mushroom(t *testing.T) {
	c := newCatalogClient(t)
	env := c.Command("catalog.cultivated.create_item", map[string]any{
		"name": "Шиитаке", "kind": "MUSHROOM", "category": "MUSHROOM", "family": "Omphalotaceae",
	})
	if !env.Success {
		t.Fatalf("create mushroom: %+v", env.Error)
	}
}

func TestE2E_Cultivated_CreateItem_Animal(t *testing.T) {
	c := newCatalogClient(t)
	env := c.Command("catalog.cultivated.create_item", map[string]any{
		"name": "Курица", "kind": "ANIMAL", "category": "POULTRY", "family": "Phasianidae",
	})
	if !env.Success {
		t.Fatalf("create animal: %+v", env.Error)
	}
}

func TestE2E_Cultivated_CreateItem_MissingRequired(t *testing.T) {
	c := newCatalogClient(t)
	cases := []struct {
		name string
		body map[string]any
	}{
		{"no name", map[string]any{"kind": "PLANT", "category": "X", "family": "Y"}},
		{"no kind", map[string]any{"name": "X", "category": "X", "family": "Y"}},
		{"no category", map[string]any{"name": "X", "kind": "PLANT", "family": "Y"}},
		{"no family", map[string]any{"name": "X", "kind": "PLANT", "category": "Y"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := c.Command("catalog.cultivated.create_item", tc.body)
			if env.Success {
				t.Errorf("expected validation error, got success")
			}
		})
	}
}

func TestE2E_Cultivated_CreateItem_InvalidKind(t *testing.T) {
	c := newCatalogClient(t)
	env := c.Command("catalog.cultivated.create_item", map[string]any{
		"name": "X", "kind": "BACTERIA", "category": "X", "family": "Y",
	})
	if env.Success {
		t.Fatal("expected validation error for invalid kind")
	}
}

// --- list_items ---

func TestE2E_Cultivated_ListItems_Empty(t *testing.T) {
	c := newCatalogClient(t)
	env := c.Query("catalog.cultivated.list_items", map[string]any{})
	if !env.Success {
		t.Fatalf("list_items: %+v", env.Error)
	}
	var items []cultivatedListItem
	json.Unmarshal(env.Data, &items)
	if len(items) != 0 {
		t.Errorf("expected 0, got %d", len(items))
	}
}

func TestE2E_Cultivated_ListItems_AfterCreate(t *testing.T) {
	c := newCatalogClient(t)
	createPlantItem(t, c, "Чеснок")

	env := c.Query("catalog.cultivated.list_items", map[string]any{})
	var items []cultivatedListItem
	json.Unmarshal(env.Data, &items)
	if len(items) != 1 {
		t.Fatalf("expected 1, got %d", len(items))
	}
	if items[0].Name != "Чеснок" || items[0].Kind != "PLANT" {
		t.Errorf("unexpected item: %+v", items[0])
	}
}

func TestE2E_Cultivated_ListItems_FilterByKind(t *testing.T) {
	c := newCatalogClient(t)
	createPlantItem(t, c, "Чеснок")
	c.Command("catalog.cultivated.create_item", map[string]any{
		"name": "Шиитаке", "kind": "MUSHROOM", "category": "MUSHROOM", "family": "Omphalotaceae",
	})

	env := c.Query("catalog.cultivated.list_items", map[string]any{"kind": "PLANT"})
	var items []cultivatedListItem
	json.Unmarshal(env.Data, &items)
	if len(items) != 1 || items[0].Kind != "PLANT" {
		t.Errorf("expected 1 PLANT, got %+v", items)
	}
}

func TestE2E_Cultivated_ListItems_Search(t *testing.T) {
	c := newCatalogClient(t)
	createPlantItem(t, c, "Чеснок")
	createPlantItem(t, c, "Лук")

	env := c.Query("catalog.cultivated.list_items", map[string]any{"search": "чес"})
	var items []cultivatedListItem
	json.Unmarshal(env.Data, &items)
	if len(items) != 1 || items[0].Name != "Чеснок" {
		t.Errorf("expected 1 match, got %+v", items)
	}
}

// --- one_item ---

func TestE2E_Cultivated_OneItem(t *testing.T) {
	c := newCatalogClient(t)
	id := createPlantItem(t, c, "Чеснок")

	env := c.Query("catalog.cultivated.one_item", map[string]any{"id": id})
	if !env.Success {
		t.Fatalf("one_item: %+v", env.Error)
	}
	var d cultivatedDetail
	json.Unmarshal(env.Data, &d)
	if d.ID != id || d.Name != "Чеснок" {
		t.Errorf("unexpected detail: %+v", d)
	}
}

func TestE2E_Cultivated_OneItem_NotFound(t *testing.T) {
	c := newCatalogClient(t)
	env := c.Query("catalog.cultivated.one_item", map[string]any{
		"id": "11111111-1111-1111-1111-111111111111",
	})
	if env.Success {
		t.Fatal("expected not found error")
	}
}

// --- create_variant ---

func TestE2E_Cultivated_CreateVariant_Variety(t *testing.T) {
	c := newCatalogClient(t)
	itemID := createPlantItem(t, c, "Чеснок")

	env := c.Command("catalog.cultivated.create_variant", map[string]any{
		"cultivatedItemId": itemID,
		"name":             "Любаша",
		"variantType":      "VARIETY",
		"variantProfile":   map[string]any{"note": "test"},
	})
	if !env.Success {
		t.Fatalf("create_variant: %+v", env.Error)
	}
	var d idResp
	json.Unmarshal(env.Data, &d)
	if d.ID == "" {
		t.Error("expected non-empty variant id")
	}
}

func TestE2E_Cultivated_CreateVariant_IncompatibleType(t *testing.T) {
	c := newCatalogClient(t)
	itemID := createPlantItem(t, c, "Чеснок")

	// PLANT не совместим с STRAIN/BREED
	env := c.Command("catalog.cultivated.create_variant", map[string]any{
		"cultivatedItemId": itemID,
		"name":             "X",
		"variantType":      "STRAIN",
	})
	if env.Success {
		t.Fatal("expected incompatibility error")
	}
}

func TestE2E_Cultivated_CreateVariant_InvalidType(t *testing.T) {
	c := newCatalogClient(t)
	itemID := createPlantItem(t, c, "Чеснок")
	env := c.Command("catalog.cultivated.create_variant", map[string]any{
		"cultivatedItemId": itemID,
		"name":             "X",
		"variantType":      "BOGUS",
	})
	if env.Success {
		t.Fatal("expected validation error")
	}
}

// --- list_variants / one_variant ---

func TestE2E_Cultivated_ListVariants(t *testing.T) {
	c := newCatalogClient(t)
	itemID := createPlantItem(t, c, "Чеснок")
	c.Command("catalog.cultivated.create_variant", map[string]any{
		"cultivatedItemId": itemID, "name": "Любаша", "variantType": "VARIETY",
	})

	env := c.Query("catalog.cultivated.list_variants", map[string]any{
		"cultivatedItemId": itemID,
	})
	if !env.Success {
		t.Fatalf("list_variants: %+v", env.Error)
	}
	var items []variantListItem
	json.Unmarshal(env.Data, &items)
	if len(items) != 1 || items[0].Name != "Любаша" {
		t.Errorf("unexpected variants: %+v", items)
	}
}

func TestE2E_Cultivated_OneVariant(t *testing.T) {
	c := newCatalogClient(t)
	itemID := createPlantItem(t, c, "Чеснок")

	ve := c.Command("catalog.cultivated.create_variant", map[string]any{
		"cultivatedItemId": itemID, "name": "Любаша", "variantType": "VARIETY",
	})
	var v idResp
	json.Unmarshal(ve.Data, &v)

	env := c.Query("catalog.cultivated.one_variant", map[string]any{"id": v.ID})
	if !env.Success {
		t.Fatalf("one_variant: %+v", env.Error)
	}
	var d variantDetail
	json.Unmarshal(env.Data, &d)
	if d.ID != v.ID || d.VariantType != "VARIETY" {
		t.Errorf("unexpected detail: %+v", d)
	}
}

// --- update_item_profile ---

func TestE2E_Cultivated_UpdateProfile(t *testing.T) {
	c := newCatalogClient(t)
	id := createPlantItem(t, c, "Чеснок")

	env := c.Command("catalog.cultivated.update_item_profile", map[string]any{
		"id":             id,
		"growingProfile": map[string]any{"agronomy": map[string]any{}},
	})
	if !env.Success {
		t.Fatalf("update_item_profile: %+v", env.Error)
	}
}

func TestE2E_Cultivated_UpdateProfile_MissingID(t *testing.T) {
	c := newCatalogClient(t)
	env := c.Command("catalog.cultivated.update_item_profile", map[string]any{
		"growingProfile": map[string]any{"agronomy": map[string]any{}},
	})
	if env.Success {
		t.Fatal("expected validation error")
	}
}

// --- isolation ---

func TestE2E_Cultivated_IsolatedBetweenOrganizations(t *testing.T) {
	c1 := e2e.NewClient(t, "all")
	c1.SetupOrg(t, "cat1@example.com", "cat1", "secret123", "Кат1")
	createPlantItem(t, c1, "Чеснок")

	c2 := e2e.NewClient(t, "all")
	c2.SetupOrg(t, "cat2@example.com", "cat2", "secret123", "Кат2")

	var items1, items2 []cultivatedListItem
	json.Unmarshal(c1.Query("catalog.cultivated.list_items", map[string]any{}).Data, &items1)
	json.Unmarshal(c2.Query("catalog.cultivated.list_items", map[string]any{}).Data, &items2)

	if len(items1) != 1 {
		t.Errorf("org1: expected 1, got %d", len(items1))
	}
	if len(items2) != 0 {
		t.Errorf("org2: expected 0, got %d", len(items2))
	}
}
