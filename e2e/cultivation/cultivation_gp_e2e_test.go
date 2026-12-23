//go:build integration

package cultivation_test

import (
	"encoding/json"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/testutil/e2e"
)

type idResp struct {
	ID string `json:"id"`
}

type gpListItem struct {
	ID                    string `json:"id"`
	Name                  string `json:"name"`
	CultivatedItemID      string `json:"cultivatedItemId"`
	CultivatedVariantID   string `json:"cultivatedVariantId"`
	StagesCount           int    `json:"stagesCount"`
	EstimatedDurationDays int    `json:"estimatedDurationDays"`
}

type gpDetail struct {
	ID                    string `json:"id"`
	Name                  string `json:"name"`
	Description           string `json:"description"`
	CultivatedItemID      string `json:"cultivatedItemId"`
	EstimatedDurationDays int    `json:"estimatedDurationDays"`
	Stages                []struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		Type  string `json:"type"`
		Order int    `json:"order"`
	} `json:"stages"`
}

func newGPClient(t *testing.T, inMemory bool) *e2e.Client {
	t.Helper()
	var c *e2e.Client
	if inMemory {
		c = e2e.NewInMemoryClient(t)
	} else {
		c = e2e.NewClient(t, "all")
	}
	c.SetupOrg(t, "gp@example.com", "gp", "secret123", "GP-ферма")
	return c
}

// makeCultivatedItem — создаёт cultivated item через API (нужен для gp.create).
func makeCultivatedItem(t *testing.T, c *e2e.Client) string {
	t.Helper()
	env := c.Command("catalog.cultivated.create_item", map[string]any{
		"name": "Пальма", "kind": "PLANT", "category": "VEGETABLE", "family": "Amaryllidaceae",
	})
	if !env.Success {
		t.Fatalf("create_item: %+v", env.Error)
	}
	var d idResp
	json.Unmarshal(env.Data, &d)
	return d.ID
}

func makePlan(t *testing.T, c *e2e.Client, itemID string, extra map[string]any) string {
	t.Helper()
	body := map[string]any{
		"cultivatedItemId": itemID,
		"name":             "План чеснока",
	}
	for k, v := range extra {
		body[k] = v
	}
	env := c.Command("cultivation.gp.create", body)
	if !env.Success {
		t.Fatalf("gp.create: %+v", env.Error)
	}
	var d idResp
	json.Unmarshal(env.Data, &d)
	if d.ID == "" {
		t.Fatalf("empty plan id, data=%s", string(env.Data))
	}
	return d.ID
}

// --- create ---

func TestE2E_GP_Create_Success(t *testing.T) {
	c := newGPClient(t, true)
	itemID := makeCultivatedItem(t, c)
	id := makePlan(t, c, itemID, nil)
	if id == "" {
		t.Fatal("empty plan id")
	}
}

func TestE2E_GP_Create_MissingRequired(t *testing.T) {
	c := newGPClient(t, true)
	env := c.Command("cultivation.gp.create", map[string]any{"name": "Без item"})
	if env.Success {
		t.Fatal("expected validation error")
	}
}

// --- update ---

func TestE2E_GP_Update_NameDescription(t *testing.T) {
	c := newGPClient(t, false)
	itemID := makeCultivatedItem(t, c)
	planID := makePlan(t, c, itemID, nil)

	env := c.Command("cultivation.gp.update", map[string]any{
		"id":          planID,
		"name":        "Новое имя",
		"description": "Новое описание",
	})
	if !env.Success {
		t.Fatalf("gp.update: %+v", env.Error)
	}

	var d gpDetail
	json.Unmarshal(c.Query("cultivation.gp.one", map[string]any{"id": planID}).Data, &d)
	if d.Name != "Новое имя" {
		t.Errorf("name: got %q", d.Name)
	}
}

// --- stages ---

func TestE2E_GP_AddStage(t *testing.T) {
	c := newGPClient(t, true)
	itemID := makeCultivatedItem(t, c)
	planID := makePlan(t, c, itemID, nil)

	env := c.Command("cultivation.gp.add_stage", map[string]any{
		"planId": planID,
		"stage": map[string]any{
			"name":         "Посадка",
			"type":         "PLANTING",
			"order":        1,
			"durationDays": 5,
		},
	})
	if !env.Success {
		t.Fatalf("add_stage: %+v", env.Error)
	}
}

func TestE2E_GP_AddStage_WithOperations(t *testing.T) {
	c := newGPClient(t, true)
	itemID := makeCultivatedItem(t, c)
	planID := makePlan(t, c, itemID, nil)

	env := c.Command("cultivation.gp.add_stage", map[string]any{
		"planId": planID,
		"stage": map[string]any{
			"name": "Полив", "type": "CARE", "order": 2, "durationDays": 30,
			"operations": []map[string]any{
				{
					"name":       "Полить",
					"recurrence": map[string]any{"everyDays": 2, "maxTimes": 15},
					"resources": []map[string]any{
						{"type": "WATER", "name": "Вода", "amount": 10, "unit": "л", "perArea": true},
					},
				},
			},
		},
	})
	if !env.Success {
		t.Fatalf("add_stage with ops: %+v", env.Error)
	}
}

func TestE2E_GP_AddStage_InvalidStageType(t *testing.T) {
	c := newGPClient(t, true)
	itemID := makeCultivatedItem(t, c)
	planID := makePlan(t, c, itemID, nil)

	env := c.Command("cultivation.gp.add_stage", map[string]any{
		"planId": planID,
		"stage":  map[string]any{"name": "X", "type": "BOGUS", "order": 1},
	})
	if env.Success {
		t.Fatal("expected validation error for invalid stage type")
	}
}

func TestE2E_GP_UpdateStage(t *testing.T) {
	c := newGPClient(t, false)
	itemID := makeCultivatedItem(t, c)
	planID := makePlan(t, c, itemID, nil)

	// Создаём stage, читаем его id из detail
	c.Command("cultivation.gp.add_stage", map[string]any{
		"planId": planID,
		"stage":  map[string]any{"name": "Посадка", "type": "PLANTING", "order": 1, "durationDays": 5},
	})
	var d gpDetail
	json.Unmarshal(c.Query("cultivation.gp.one", map[string]any{"id": planID}).Data, &d)
	if len(d.Stages) == 0 {
		t.Fatal("no stages after add")
	}
	stageID := d.Stages[0].ID

	// UpdateStage требует StageDTO, но по DTO нет поля stageId — вероятно,
	// stage передаётся с тем же Order/Name и идентифицируется по ID внутри.
	// Пока пробуем без stageId — если API не поддерживает, тест выявит это.
	env := c.Command("cultivation.gp.update_stage", map[string]any{
		"planId": planID,
		"stage": map[string]any{
			"name": "Посадка (обновлено)", "type": "PLANTING", "order": 1, "durationDays": 7,
		},
	})
	if !env.Success {
		t.Fatalf("update_stage: %+v (stageID=%d)", env.Error, stageID)
	}
}

func TestE2E_GP_RemoveStage(t *testing.T) {
	c := newGPClient(t, false)
	itemID := makeCultivatedItem(t, c)
	planID := makePlan(t, c, itemID, nil)

	c.Command("cultivation.gp.add_stage", map[string]any{
		"planId": planID,
		"stage":  map[string]any{"name": "Посадка", "type": "PLANTING", "order": 1},
	})
	var d gpDetail
	json.Unmarshal(c.Query("cultivation.gp.one", map[string]any{"id": planID}).Data, &d)
	if len(d.Stages) == 0 {
		t.Fatal("no stages")
	}

	env := c.Command("cultivation.gp.remove_stage", map[string]any{
		"planId":  planID,
		"stageId": d.Stages[0].ID,
	})
	if !env.Success {
		t.Fatalf("remove_stage: %+v", env.Error)
	}
}

// --- archive ---

func TestE2E_GP_Archive(t *testing.T) {
	c := newGPClient(t, true)
	itemID := makeCultivatedItem(t, c)
	planID := makePlan(t, c, itemID, nil)

	env := c.Command("cultivation.gp.archive", map[string]any{"id": planID})
	if !env.Success {
		t.Fatalf("gp.archive: %+v", env.Error)
	}
}

// --- list ---

func TestE2E_GP_List_Empty(t *testing.T) {
	c := newGPClient(t, false)
	env := c.Query("cultivation.gp.list", map[string]any{})
	if !env.Success {
		t.Fatalf("list: %+v", env.Error)
	}
	var items []gpListItem
	json.Unmarshal(env.Data, &items)
	if len(items) != 0 {
		t.Errorf("expected 0, got %d", len(items))
	}
}

func TestE2E_GP_List_AfterCreate(t *testing.T) {
	c := newGPClient(t, false)
	itemID := makeCultivatedItem(t, c)
	makePlan(t, c, itemID, nil)

	env := c.Query("cultivation.gp.list", map[string]any{})
	var items []gpListItem
	json.Unmarshal(env.Data, &items)
	if len(items) != 1 {
		t.Errorf("expected 1, got %d", len(items))
	}
}

func TestE2E_GP_List_FilterArchived(t *testing.T) {
	c := newGPClient(t, false)
	itemID := makeCultivatedItem(t, c)
	planID := makePlan(t, c, itemID, nil)
	c.Command("cultivation.gp.archive", map[string]any{"id": planID})

	var active, archived []gpListItem
	json.Unmarshal(c.Query("cultivation.gp.list", map[string]any{"archived": false}).Data, &active)
	json.Unmarshal(c.Query("cultivation.gp.list", map[string]any{"archived": true}).Data, &archived)

	if len(active) != 0 {
		t.Errorf("active: expected 0, got %d", len(active))
	}
	if len(archived) != 1 {
		t.Errorf("archived: expected 1, got %d", len(archived))
	}
}

// --- one ---

func TestE2E_GP_One(t *testing.T) {
	c := newGPClient(t, false)
	itemID := makeCultivatedItem(t, c)
	planID := makePlan(t, c, itemID, nil)

	env := c.Query("cultivation.gp.one", map[string]any{"id": planID})
	if !env.Success {
		t.Fatalf("one: %+v", env.Error)
	}
	var d gpDetail
	json.Unmarshal(env.Data, &d)
	if d.ID != planID {
		t.Errorf("id: got %q", d.ID)
	}
}

func TestE2E_GP_One_NotFound(t *testing.T) {
	c := newGPClient(t, false)
	env := c.Query("cultivation.gp.one", map[string]any{
		"id": "11111111-1111-1111-1111-111111111111",
	})
	if env.Success {
		t.Fatal("expected not found")
	}
}
