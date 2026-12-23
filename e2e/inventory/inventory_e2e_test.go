//go:build integration

package inventory_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/testutil/e2e"
)

type idResp struct {
	ID string `json:"id"`
}

type stockItemDTO struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Kind     string  `json:"kind"`
	Unit     string  `json:"unit"`
	Quantity float64 `json:"quantity"`
}

func newInventoryClient(t *testing.T, inMemory bool) *e2e.Client {
	t.Helper()
	var c *e2e.Client
	if inMemory {
		c = e2e.NewInMemoryClient(t)
	} else {
		c = e2e.NewClient(t, "all")
	}
	c.SetupOrg(t, "inv@example.com", "inv", "secret123", "Inv-ферма")
	return c
}

func createStockItem(t *testing.T, c *e2e.Client, name string) string {
	t.Helper()
	env := c.Command("inventory.stock.create", map[string]any{
		"name":     name,
		"category": "FERTILIZERS",
		"kind":     "PURCHASED",
		"unit":     "KG",
		"quantity": 0,
	})
	if !env.Success {
		t.Fatalf("stock.create(%s): %+v", name, env.Error)
	}
	var d idResp
	json.Unmarshal(env.Data, &d)
	if d.ID == "" {
		t.Fatalf("empty stock item id, data=%s", string(env.Data))
	}
	return d.ID
}

// --- create ---

func TestE2E_Inventory_CreateStockItem_Success(t *testing.T) {
	c := newInventoryClient(t, true)
	id := createStockItem(t, c, "Аммофос")
	if id == "" {
		t.Fatal("empty id")
	}
}

func TestE2E_Inventory_CreateStockItem_WithAllFields(t *testing.T) {
	c := newInventoryClient(t, true)
	env := c.Command("inventory.stock.create", map[string]any{
		"name":        "Аммофос",
		"sku":         "AMM-001",
		"category":    "FERTILIZERS",
		"kind":        "PURCHASED",
		"unit":        "KG",
		"quantity":    100,
		"minQuantity": 10.0,
		"unitCost":    25.5,
		"location":    "Склад A",
		"notes":       "Партия 1",
	})
	if !env.Success {
		t.Fatalf("stock.create: %+v", env.Error)
	}
}

func TestE2E_Inventory_CreateStockItem_MissingRequired(t *testing.T) {
	c := newInventoryClient(t, true)
	cases := []struct {
		name string
		body map[string]any
	}{
		{"no name", map[string]any{"category": "FERTILIZERS", "kind": "PURCHASED", "unit": "KG"}},
		{"no category", map[string]any{"name": "X", "kind": "PURCHASED", "unit": "KG"}},
		{"no kind", map[string]any{"name": "X", "category": "FERTILIZERS", "unit": "KG"}},
		{"no unit", map[string]any{"name": "X", "category": "FERTILIZERS", "kind": "PURCHASED"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := c.Command("inventory.stock.create", tc.body)
			if env.Success {
				t.Errorf("expected validation error, got success")
			}
		})
	}
}

func TestE2E_Inventory_CreateStockItem_InvalidCategory(t *testing.T) {
	c := newInventoryClient(t, true)
	env := c.Command("inventory.stock.create", map[string]any{
		"name": "X", "category": "BOGUS", "kind": "PURCHASED", "unit": "KG",
	})
	if env.Success {
		t.Fatal("expected validation error for invalid category")
	}
}

func TestE2E_Inventory_CreateStockItem_InvalidKind(t *testing.T) {
	c := newInventoryClient(t, true)
	env := c.Command("inventory.stock.create", map[string]any{
		"name": "X", "category": "FERTILIZERS", "kind": "BOGUS", "unit": "KG",
	})
	if env.Success {
		t.Fatal("expected validation error for invalid kind")
	}
}

func TestE2E_Inventory_CreateStockItem_InvalidUnit(t *testing.T) {
	c := newInventoryClient(t, true)
	env := c.Command("inventory.stock.create", map[string]any{
		"name": "X", "category": "FERTILIZERS", "kind": "PURCHASED", "unit": "BOGUS",
	})
	if env.Success {
		t.Fatal("expected validation error for invalid unit")
	}
}

// --- add ---

func TestE2E_Inventory_AddStock_Success(t *testing.T) {
	c := newInventoryClient(t, true)
	id := createStockItem(t, c, "Аммофос")

	env := c.Command("inventory.stock.add", map[string]any{"id": id, "amount": 50})
	if !env.Success {
		t.Fatalf("stock.add: %+v", env.Error)
	}
}

func TestE2E_Inventory_AddStock_ZeroAmount(t *testing.T) {
	c := newInventoryClient(t, true)
	id := createStockItem(t, c, "Аммофос")

	env := c.Command("inventory.stock.add", map[string]any{"id": id, "amount": 0})
	if env.Success {
		t.Fatal("expected validation error for amount=0 (gt=0)")
	}
}

func TestE2E_Inventory_AddStock_NegativeAmount(t *testing.T) {
	c := newInventoryClient(t, true)
	id := createStockItem(t, c, "Аммофос")

	env := c.Command("inventory.stock.add", map[string]any{"id": id, "amount": -5})
	if env.Success {
		t.Fatal("expected validation error for negative amount")
	}
}

func TestE2E_Inventory_AddStock_MissingID(t *testing.T) {
	c := newInventoryClient(t, true)
	env := c.Command("inventory.stock.add", map[string]any{"amount": 5})
	if env.Success {
		t.Fatal("expected validation error for missing id")
	}
}

// --- write_off ---

func TestE2E_Inventory_WriteOff_Success(t *testing.T) {
	c := newInventoryClient(t, true)
	id := createStockItem(t, c, "Аммофос")
	c.Command("inventory.stock.add", map[string]any{"id": id, "amount": 100})

	env := c.Command("inventory.stock.write_off", map[string]any{"id": id, "amount": 30})
	if !env.Success {
		t.Fatalf("stock.write_off: %+v", env.Error)
	}
}

func TestE2E_Inventory_WriteOff_ZeroAmount(t *testing.T) {
	c := newInventoryClient(t, true)
	id := createStockItem(t, c, "Аммофос")

	env := c.Command("inventory.stock.write_off", map[string]any{"id": id, "amount": 0})
	if env.Success {
		t.Fatal("expected validation error for amount=0")
	}
}

func TestE2E_Inventory_WriteOff_MoreThanStock(t *testing.T) {
	c := newInventoryClient(t, true)
	id := createStockItem(t, c, "Аммофос")
	c.Command("inventory.stock.add", map[string]any{"id": id, "amount": 10})

	env := c.Command("inventory.stock.write_off", map[string]any{"id": id, "amount": 100})
	if env.Success {
		t.Fatal("expected error for writing off more than available")
	}
}

// --- adjust ---

func TestE2E_Inventory_AdjustStock_Success(t *testing.T) {
	c := newInventoryClient(t, true)
	id := createStockItem(t, c, "Аммофос")
	c.Command("inventory.stock.add", map[string]any{"id": id, "amount": 100})

	env := c.Command("inventory.stock.adjust", map[string]any{"id": id, "newQuantity": 75})
	if !env.Success {
		t.Fatalf("stock.adjust: %+v", env.Error)
	}
}

func TestE2E_Inventory_AdjustStock_NegativeQuantity(t *testing.T) {
	c := newInventoryClient(t, true)
	id := createStockItem(t, c, "Аммофос")

	env := c.Command("inventory.stock.adjust", map[string]any{"id": id, "newQuantity": -1})
	if env.Success {
		t.Fatal("expected validation error for newQuantity<0")
	}
}

func TestE2E_Inventory_AdjustStock_ZeroIsAllowed(t *testing.T) {
	c := newInventoryClient(t, true)
	id := createStockItem(t, c, "Аммофос")
	c.Command("inventory.stock.add", map[string]any{"id": id, "amount": 10})

	env := c.Command("inventory.stock.adjust", map[string]any{"id": id, "newQuantity": 0})
	if !env.Success {
		t.Fatalf("adjust to 0: %+v", env.Error)
	}
}

// --- archive ---

func TestE2E_Inventory_ArchiveStockItem_Success(t *testing.T) {
	c := newInventoryClient(t, true)
	id := createStockItem(t, c, "Аммофос")

	env := c.Command("inventory.stock.archive", map[string]any{"id": id})
	if !env.Success {
		t.Fatalf("stock.archive: %+v", env.Error)
	}
}

func TestE2E_Inventory_ArchiveStockItem_MissingID(t *testing.T) {
	c := newInventoryClient(t, true)
	env := c.Command("inventory.stock.archive", map[string]any{})
	if env.Success {
		t.Fatal("expected validation error for missing id")
	}
}

// --- full flow ---

func TestE2E_Inventory_FullFlow(t *testing.T) {
	c := newInventoryClient(t, true)
	id := createStockItem(t, c, "Аммофос")

	steps := []struct {
		name string
		cmd  string
		body map[string]any
	}{
		{"add", "inventory.stock.add", map[string]any{"id": id, "amount": 100}},
		{"write_off", "inventory.stock.write_off", map[string]any{"id": id, "amount": 20}},
		{"adjust", "inventory.stock.adjust", map[string]any{"id": id, "newQuantity": 75}},
		{"archive", "inventory.stock.archive", map[string]any{"id": id}},
	}
	for _, s := range steps {
		if env := c.Command(s.cmd, s.body); !env.Success {
			t.Fatalf("step %s: %+v", s.name, env.Error)
		}
	}
}

// --- query: one/list (postgres, проекции) ---

func TestE2E_Inventory_GetOne_AfterCreate(t *testing.T) {
	c := newInventoryClient(t, false) // query — проекция (postgres)
	id := createStockItem(t, c, "Аммофос")
	c.Command("inventory.stock.add", map[string]any{"id": id, "amount": 42})

	env := c.Query("inventory.stock.one", map[string]any{"id": id})
	if !env.Success {
		t.Fatalf("stock.one: %+v", env.Error)
	}
	var d stockItemDTO
	json.Unmarshal(env.Data, &d)
	if d.ID != id {
		t.Errorf("id: got %q, want %q", d.ID, id)
	}
	if d.Name != "Аммофос" {
		t.Errorf("name: got %q", d.Name)
	}
	if d.Quantity != 42 {
		t.Errorf("quantity: got %v, want 42", d.Quantity)
	}
}

func TestE2E_Inventory_List(t *testing.T) {
	c := newInventoryClient(t, false)
	createStockItem(t, c, "Аммофос")
	createStockItem(t, c, "Карбамид")

	env := c.Query("inventory.stock.list", map[string]any{})
	if !env.Success {
		t.Fatalf("stock.list: %+v", env.Error)
	}
	var items []stockItemDTO
	json.Unmarshal(env.Data, &items)
	if len(items) != 2 {
		t.Errorf("expected 2, got %d", len(items))
	}
}

// --- security ---

func TestE2E_Inventory_Unauthorized(t *testing.T) {
	c := e2e.NewClient(t, "all")
	status, env := c.PostWithoutAuth("/api/commands/inventory.stock.create", map[string]any{
		"name": "X", "category": "FERTILIZERS", "kind": "PURCHASED", "unit": "KG",
	})
	if status != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", status)
	}
	if env.Success {
		t.Error("expected success=false")
	}
}

// --- isolation ---

//func TestE2E_Inventory_IsolatedBetweenOrgs(t *testing.T) {
//	// Один Postgres-контейнер, два клиента — но NewClient создаёт новый контейнер.
//	// Для реальной изоляции нужен NewClientWithDB. Пока — smoke: org2 не видит
//	// item org1 через query stock.one.
//	c1 := e2e.NewClient(t, "all")
//	c1.SetupOrg(t, "inv1@example.com", "inv1", "secret123", "Inv1")
//	id1 := createStockItem(t, c1, "Товар 1")
//
//	c2 := e2e.NewClient(t, "all")
//	c2.SetupOrg(t, "inv2@example.com", "inv2", "secret123", "Inv2")
//
//	env := c2.Query("inventory.stock.one", map[string]any{"id": id1})
//	if env.Success {
//		t.Fatal("org2 should not see org1's stock item")
//	}
//}
