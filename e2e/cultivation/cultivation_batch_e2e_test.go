//go:build integration

package cultivation_test

import (
	"encoding/json"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/testutil/e2e"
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

// setupBatchDeps создаёт cultivated item + production unit через API.
func setupBatchDeps(t *testing.T, c *e2e.Client) (itemID, unitID string) {
	t.Helper()
	// cultivated
	ci := c.Command("catalog.cultivated.create_item", map[string]any{
		"name": "Пальма", "kind": "PLANT", "category": "VEGETABLE", "family": "Amaryllidaceae",
		"growingProfile": map[string]any{
			"agronomy": map[string]any{
				"ThermalRequirements": map[string]any{
					"BaseTemperature":  12,
					"UpperTemperature": 14,
				},
			},
		},
	})
	if !ci.Success {
		t.Fatalf("create_item: %+v", ci.Error)
	}
	var cd idResp
	json.Unmarshal(ci.Data, &cd)

	// production unit
	pu := c.Command("spatial.pu.create", map[string]any{
		"type": "BED", "name": "Грядка",
	})
	if !pu.Success {
		t.Fatalf("pu.create: %+v", pu.Error)
	}
	var pd idResp
	json.Unmarshal(pu.Data, &pd)

	return cd.ID, pd.ID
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
