//go:build integration

package cultivation_test

import (
	"encoding/json"
	"testing"

	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/testutil/e2e"
	dbtest "github.com/samurenkoroma/agro-platform/internal/testutil/postgres"
)

type batchListItem struct {
	ID             string `json:"id"`
	Status         string `json:"status"`
	CultivatedItem struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"cultivatedItem"`
	ProductionUnit struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"productionUnit"`
	Plan *struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"plan"`
}

type batchDetail struct {
	ID                string  `json:"id"`
	Status            string  `json:"status"`
	CultivatedItemID  string  `json:"cultivatedItemId"`
	ProductionUnitID  string  `json:"productionUnitId"`
	PlanID            string  `json:"planId"`
	HarvestedCount    int     `json:"harvestedCount"`
	HarvestedWeightKg float64 `json:"harvestedWeightKg"`
}

func newBatchClient(t *testing.T, inMemory bool) *e2e.Client {
	t.Helper()
	var c *e2e.Client
	if inMemory {
		c = e2e.NewInMemoryClient(t)
	} else {
		c = e2e.NewClient(t, "all")
	}
	c.SetupOrg(t, "batch@example.com", "batch", "secret123", "Batch-ферма")
	return c
}

func setupBatchDeps(t *testing.T, c *e2e.Client) (itemID, unitID string) {
	t.Helper()

	// 1. Попробовать найти существующий item (глобальный справочник).
	itemID = findFirstCultivatedItem(t, c, "чес")
	if itemID == "" {
		// Fallback: создать с уникальным именем (для in-memory без seed).
		itemID = createUniquePlantItem(t, c)
	}

	// 2. Создать production unit.
	pu := c.Command("spatial.pu.create", map[string]any{
		"type": "BED", "name": "Грядка",
	})
	if !pu.Success {
		t.Fatalf("pu.create: %+v", pu.Error)
	}
	var pd idResp
	json.Unmarshal(pu.Data, &pd)
	if pd.ID == "" {
		t.Fatalf("empty pu id, data=%s", string(pu.Data))
	}
	unitID = pd.ID

	return itemID, unitID
}

func findFirstCultivatedItem(t *testing.T, c *e2e.Client, search string) string {
	t.Helper()
	env := c.Query("catalog.cultivated.list_items", map[string]any{"search": search})
	if !env.Success {
		return "" // query может не работать в in-memory (проекция postgres)
	}
	var items []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(env.Data, &items); err != nil {
		return ""
	}
	if len(items) == 0 {
		return ""
	}
	return items[0].ID
}

func createUniquePlantItem(t *testing.T, c *e2e.Client) string {
	t.Helper()
	name := "Пальма-" + vo.NewID().String()[:8]
	env := c.Command("catalog.cultivated.create_item", map[string]any{
		"name": name, "kind": "PLANT", "category": "VEGETABLE", "family": "Amaryllidaceae",
		"growingProfile": map[string]any{
			"agronomy": map[string]any{
				"ThermalRequirements": map[string]any{
					"BaseTemperature":  12,
					"UpperTemperature": 14,
				},
			},
		},
	})
	if !env.Success {
		t.Fatalf("create_item(%s): %+v", name, env.Error)
	}
	var d idResp
	json.Unmarshal(env.Data, &d)
	if d.ID == "" {
		t.Fatalf("empty item id, data=%s", string(env.Data))
	}
	return d.ID
}

func createBatch(t *testing.T, c *e2e.Client, body map[string]any) string {
	t.Helper()
	env := c.Command("cultivation.batch.create", body)
	if !env.Success {
		t.Fatalf("batch.create: %+v", env.Error)
	}
	var d idResp
	json.Unmarshal(env.Data, &d)
	if d.ID == "" {
		t.Fatalf("empty batch id, data=%s", string(env.Data))
	}
	return d.ID
}

// --- create ---

func TestE2E_Batch_Create_Minimal(t *testing.T) {
	c := newBatchClient(t, true)
	itemID, unitID := setupBatchDeps(t, c)
	createBatch(t, c, map[string]any{
		"cultivatedItemId": itemID,
		"productionUnitId": unitID,
	})
}

func TestE2E_Batch_Create_WithSpacing(t *testing.T) {
	c := newBatchClient(t, true)
	itemID, unitID := setupBatchDeps(t, c)
	createBatch(t, c, map[string]any{
		"cultivatedItemId": itemID,
		"productionUnitId": unitID,
		"spacing": map[string]any{
			"rowDistanceCm":        30.0,
			"plantDistanceCm":      10.0,
			"plantsPerSquareMeter": 33.0,
			"depthCm":              5.0,
		},
	})
}

func TestE2E_Batch_Create_WithQuantity(t *testing.T) {
	c := newBatchClient(t, true)
	itemID, unitID := setupBatchDeps(t, c)
	createBatch(t, c, map[string]any{
		"cultivatedItemId": itemID,
		"productionUnitId": unitID,
		"quantity": map[string]any{
			"seedsCount":   100,
			"seedsWeightG": 50.0,
			"areaM2":       10.0,
		},
	})
}

func TestE2E_Batch_Create_MissingRequired(t *testing.T) {
	c := newBatchClient(t, true)
	env := c.Command("cultivation.batch.create", map[string]any{
		"cultivatedItemId": "11111111-1111-1111-1111-111111111111",
	})
	if env.Success {
		t.Fatal("expected validation error for missing productionUnitId")
	}
}

// --- lifecycle (IDCommand) ---

func TestE2E_Batch_Start(t *testing.T) {
	c := newBatchClient(t, true)
	itemID, unitID := setupBatchDeps(t, c)
	batchID := createBatch(t, c, map[string]any{
		"cultivatedItemId": itemID, "productionUnitId": unitID,
	})
	env := c.Command("cultivation.batch.start", map[string]any{"id": batchID})
	if !env.Success {
		t.Fatalf("batch.start: %+v", env.Error)
	}
}

func TestE2E_Batch_SetFruiting(t *testing.T) {
	c := newBatchClient(t, true)
	itemID, unitID := setupBatchDeps(t, c)
	batchID := createBatch(t, c, map[string]any{
		"cultivatedItemId": itemID, "productionUnitId": unitID,
	})
	c.Command("cultivation.batch.start", map[string]any{"id": batchID})

	env := c.Command("cultivation.batch.set_fruiting", map[string]any{"id": batchID})
	if !env.Success {
		t.Fatalf("set_fruiting: %+v", env.Error)
	}
}

func TestE2E_Batch_StartHarvesting(t *testing.T) {
	c := newBatchClient(t, true)
	itemID, unitID := setupBatchDeps(t, c)
	batchID := createBatch(t, c, map[string]any{
		"cultivatedItemId": itemID, "productionUnitId": unitID,
	})
	c.Command("cultivation.batch.start", map[string]any{"id": batchID})

	env := c.Command("cultivation.batch.start_harvesting", map[string]any{"id": batchID})
	if !env.Success {
		t.Fatalf("start_harvesting: %+v", env.Error)
	}
}

func TestE2E_Batch_Harvest(t *testing.T) {
	c := newBatchClient(t, true)
	itemID, unitID := setupBatchDeps(t, c)
	batchID := createBatch(t, c, map[string]any{
		"cultivatedItemId": itemID, "productionUnitId": unitID,
	})
	c.Command("cultivation.batch.start", map[string]any{"id": batchID})
	c.Command("cultivation.batch.start_harvesting", map[string]any{"id": batchID})

	env := c.Command("cultivation.batch.harvest", map[string]any{
		"id":        batchID,
		"weight_kg": 12.5,
		"count":     100,
	})
	if !env.Success {
		t.Fatalf("harvest: %+v", env.Error)
	}
}

func TestE2E_Batch_Complete(t *testing.T) {
	c := newBatchClient(t, true)
	itemID, unitID := setupBatchDeps(t, c)
	batchID := createBatch(t, c, map[string]any{
		"cultivatedItemId": itemID, "productionUnitId": unitID,
	})
	c.Command("cultivation.batch.start", map[string]any{"id": batchID})

	env := c.Command("cultivation.batch.complete", map[string]any{"id": batchID})
	if !env.Success {
		t.Fatalf("complete: %+v", env.Error)
	}
}

func TestE2E_Batch_Fail(t *testing.T) {
	c := newBatchClient(t, true)
	itemID, unitID := setupBatchDeps(t, c)
	batchID := createBatch(t, c, map[string]any{
		"cultivatedItemId": itemID, "productionUnitId": unitID,
	})
	c.Command("cultivation.batch.start", map[string]any{"id": batchID})

	env := c.Command("cultivation.batch.fail", map[string]any{"id": batchID})
	if !env.Success {
		t.Fatalf("fail: %+v", env.Error)
	}
}

func TestE2E_Batch_Archive(t *testing.T) {
	c := newBatchClient(t, true)
	itemID, unitID := setupBatchDeps(t, c)
	batchID := createBatch(t, c, map[string]any{
		"cultivatedItemId": itemID, "productionUnitId": unitID,
	})
	env := c.Command("cultivation.batch.archive", map[string]any{"id": batchID})
	if !env.Success {
		t.Fatalf("archive: %+v", env.Error)
	}
}

// --- list / one ---

func TestE2E_Batch_List_AfterCreate(t *testing.T) {
	c := newBatchClient(t, false)
	itemID, unitID := setupBatchDeps(t, c)
	createBatch(t, c, map[string]any{
		"cultivatedItemId": itemID, "productionUnitId": unitID,
	})

	env := c.Query("cultivation.batch.list", nil)
	if !env.Success {
		t.Fatalf("list: %+v", env.Error)
	}
	var items []batchListItem
	json.Unmarshal(env.Data, &items)
	if len(items) != 1 {
		t.Errorf("expected 1, got %d", len(items))
	}
}

func TestE2E_Batch_One(t *testing.T) {
	c := newBatchClient(t, false)
	itemID, unitID := setupBatchDeps(t, c)
	batchID := createBatch(t, c, map[string]any{
		"cultivatedItemId": itemID, "productionUnitId": unitID,
	})

	env := c.Query("cultivation.batch.one", map[string]any{"id": batchID})
	if !env.Success {
		t.Fatalf("one: %+v", env.Error)
	}
	var d batchDetail
	json.Unmarshal(env.Data, &d)
	if d.ID != batchID {
		t.Errorf("id: got %q", d.ID)
	}
}

func TestE2E_Batch_GDD(t *testing.T) {
	c := newBatchClient(t, false)
	itemID, unitID := setupBatchDeps(t, c)
	batchID := createBatch(t, c, map[string]any{
		"cultivatedItemId": itemID, "productionUnitId": unitID,
	})
	env := c.Query("cultivation.batch.gdd", map[string]any{"batchId": batchID})
	if !env.Success {
		t.Fatalf("gdd: %+v", env.Error)
	}
}

// --- isolation (одна БД, две организации) ---

func setupTwoOrgsBatch(t *testing.T) (orgA, orgB *e2e.Client, itemA, unitA, batchA string) {
	t.Helper()
	db := dbtest.NewTestDB(t, "all")

	orgA = e2e.NewClientWithDB(t, db)
	orgA.SetupOrg(t, "b-a@example.com", "b-a", "secret123", "Batch A")
	itemA, unitA = setupBatchDeps(t, orgA)
	batchA = createBatch(t, orgA, map[string]any{
		"cultivatedItemId": itemA,
		"productionUnitId": unitA,
	})

	orgB = e2e.NewClientWithDB(t, db)
	orgB.SetupOrg(t, "b-b@example.com", "b-b", "secret123", "Batch B")

	return orgA, orgB, itemA, unitA, batchA
}

func TestE2E_Batch_Isolation_One_Foreign(t *testing.T) {
	_, orgB, _, _, batchA := setupTwoOrgsBatch(t)

	env := orgB.Query("cultivation.batch.one", map[string]any{"id": batchA})
	if env.Success {
		t.Fatalf("org B must not read org A's batch, got data=%s", string(env.Data))
	}
}

func TestE2E_Batch_Isolation_List_DoesNotContainForeign(t *testing.T) {
	orgA, orgB, _, _, batchA := setupTwoOrgsBatch(t)

	var listA, listB []batchListItem
	if env := orgA.Query("cultivation.batch.list", nil); !env.Success {
		t.Fatalf("orgA list: %+v", env.Error)
	} else {
		json.Unmarshal(env.Data, &listA)
	}
	if env := orgB.Query("cultivation.batch.list", nil); !env.Success {
		t.Fatalf("orgB list: %+v", env.Error)
	} else {
		json.Unmarshal(env.Data, &listB)
	}

	if len(listA) != 1 || listA[0].ID != batchA {
		t.Errorf("orgA: expected own batch %s, got %+v", batchA, listA)
	}
	if len(listB) != 0 {
		t.Errorf("orgB: expected 0 batches, got %d: %+v", len(listB), listB)
	}
}

func TestE2E_Batch_Isolation_Start_Foreign(t *testing.T) {
	_, orgB, _, _, batchA := setupTwoOrgsBatch(t)

	env := orgB.Command("cultivation.batch.start", map[string]any{"id": batchA})
	if env.Success {
		t.Fatal("org B must not start org A's batch")
	}
}

func TestE2E_Batch_Isolation_Archive_Foreign(t *testing.T) {
	_, orgB, _, _, batchA := setupTwoOrgsBatch(t)

	env := orgB.Command("cultivation.batch.archive", map[string]any{"id": batchA})
	if env.Success {
		t.Fatal("org B must not archive org A's batch")
	}
}
func TestE2E_Batch_Isolation_Create_WithForeignUnit(t *testing.T) {
	db := dbtest.NewTestDB(t, "all")

	orgA := e2e.NewClientWithDB(t, db)
	orgA.SetupOrg(t, "bu-a@example.com", "bu-a", "secret123", "BU A")
	_, unitA := setupBatchDeps(t, orgA) // itemA не нужен

	orgB := e2e.NewClientWithDB(t, db)
	orgB.SetupOrg(t, "bu-b@example.com", "bu-b", "secret123", "BU B")
	itemB, _ := setupBatchDeps(t, orgB)

	// org B создаёт batch со СВОИМ item, но ЧУЖИМ productionUnitId
	env := orgB.Command("cultivation.batch.create", map[string]any{
		"cultivatedItemId": itemB,
		"productionUnitId": unitA,
	})
	if env.Success {
		t.Fatalf("org B must not create batch on org A's unit, got data=%s", string(env.Data))
	}
}

func TestE2E_Batch_Isolation_Create_WithForeignPlan(t *testing.T) {
	db := dbtest.NewTestDB(t, "all")

	orgA := e2e.NewClientWithDB(t, db)
	orgA.SetupOrg(t, "bp-a@example.com", "bp-a", "secret123", "BP A")
	itemA, _ := setupBatchDeps(t, orgA)

	gpEnv := orgA.Command("cultivation.gp.create", map[string]any{
		"cultivatedItemId": itemA,
		"name":             "План A",
	})
	if !gpEnv.Success {
		t.Fatalf("gp.create orgA: %+v", gpEnv.Error)
	}
	var planA idResp
	json.Unmarshal(gpEnv.Data, &planA)

	orgB := e2e.NewClientWithDB(t, db)
	orgB.SetupOrg(t, "bp-b@example.com", "bp-b", "secret123", "BP B")
	itemB, unitB := setupBatchDeps(t, orgB)

	env := orgB.Command("cultivation.batch.create", map[string]any{
		"cultivatedItemId": itemB,
		"productionUnitId": unitB,
		"planId":           planA.ID,
	})
	if env.Success {
		t.Fatalf("org B must not use org A's plan, got data=%s", string(env.Data))
	}
}
