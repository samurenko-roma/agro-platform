//go:build integration

package operations_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/testutil/e2e"
)

func newClient(t *testing.T, inMemory bool) *e2e.Client {
	t.Helper()
	var c *e2e.Client
	if inMemory {
		c = e2e.NewInMemoryClient(t)
	} else {
		c = e2e.NewClient(t, "all")
	}
	c.SetupOrg(t, "farmer@example.com", "farmer", "secret123", "Тестовая ферма")
	return c
}

type idData struct {
	ID string `json:"id"`
}

type taskDTO struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

// findTask ищет задачу в списке по id (get_task в API нет).
func findTask(t *testing.T, c *e2e.Client, id string) (taskDTO, bool) {
	t.Helper()
	env := c.Query("operations.task.list", map[string]any{
		"includeArchived": true,
	})
	if !env.Success {
		t.Fatalf("task.list: %+v", env.Error)
	}
	var tasks []taskDTO
	if err := json.Unmarshal(env.Data, &tasks); err != nil {
		t.Fatalf("unmarshal tasks: %v (data=%s)", err, string(env.Data))
	}
	for _, task := range tasks {
		if task.ID == id {
			return task, true
		}
	}
	return taskDTO{}, false
}

func mustTask(t *testing.T, c *e2e.Client, id string) taskDTO {
	t.Helper()
	task, ok := findTask(t, c, id)
	if !ok {
		t.Fatalf("task %s not found in list", id)
	}
	return task
}

// createTask — создаёт задачу с обязательными title + operation_type.
func createTask(t *testing.T, c *e2e.Client, title string, extra map[string]any) string {
	t.Helper()
	body := map[string]any{
		"title":          title,
		"operation_type": "IRRIGATED",
	}
	for k, v := range extra {
		body[k] = v
	}
	env := c.Command("operations.task.create", body)
	if !env.Success {
		t.Fatalf("create_task: %+v", env.Error)
	}
	var d idData
	json.Unmarshal(env.Data, &d)
	if d.ID == "" {
		t.Fatalf("expected non-empty task ID, data=%s", string(env.Data))
	}
	return d.ID
}

// --- Lifecycle ---

func TestE2E_Task_Create(t *testing.T) {
	c := newClient(t, true)

	id := createTask(t, c, "Полить рассаду", map[string]any{"priority": "HIGH"})
	if id == "" {
		t.Fatal("expected non-empty task ID")
	}
}

func TestE2E_Task_Create_MissingOperationType(t *testing.T) {
	c := newClient(t, true)

	env := c.Command("operations.task.create", map[string]any{"title": "Без типа"})
	if env.Success {
		t.Fatal("expected validation error for missing operation_type")
	}
}

func TestE2E_Task_GetAfterCreate(t *testing.T) {
	c := newClient(t, false) // list — проекция (postgres)

	id := createTask(t, c, "Задача", nil)

	task := mustTask(t, c, id)
	if task.Status != "TODO" {
		t.Errorf("status: got %s, want TODO", task.Status)
	}
	if task.Title != "Задача" {
		t.Errorf("title: got %s", task.Title)
	}
}

func TestE2E_Task_StartChangesStatus(t *testing.T) {
	c := newClient(t, false)

	id := createTask(t, c, "Задача", nil)
	if r := c.Command("operations.task.start", map[string]any{"id": id}); !r.Success {
		t.Fatalf("start_task: %+v", r.Error)
	}

	task := mustTask(t, c, id)
	if task.Status != "IN_PROGRESS" {
		t.Errorf("status: got %s, want IN_PROGRESS", task.Status)
	}
}

func TestE2E_Task_CompleteChangesStatus(t *testing.T) {
	c := newClient(t, false)

	id := createTask(t, c, "Задача", nil)
	if r := c.Command("operations.task.start", map[string]any{"id": id}); !r.Success {
		t.Fatalf("start: %+v", r.Error)
	}
	if r := c.Command("operations.task.complete", map[string]any{
		"id":     id,
		"actual": map[string]any{"waterLiters": 10},
	}); !r.Success {
		t.Fatalf("complete: %+v", r.Error)
	}

	task := mustTask(t, c, id)
	if task.Status != "DONE" {
		t.Errorf("status: got %s, want DONE", task.Status)
	}
}

func TestE2E_Task_CancelChangesStatus(t *testing.T) {
	c := newClient(t, false)

	id := createTask(t, c, "Задача", nil)
	if r := c.Command("operations.task.cancel", map[string]any{
		"id":     id,
		"reason": "дубликат",
	}); !r.Success {
		t.Fatalf("cancel: %+v", r.Error)
	}

	task := mustTask(t, c, id)
	if task.Status != "CANCELLED" {
		t.Errorf("status: got %s, want CANCELLED", task.Status)
	}
}

func TestE2E_Task_FullLifecycle(t *testing.T) {
	c := newClient(t, false)

	id := createTask(t, c, "Полный цикл", nil)

	check := func(want string) {
		t.Helper()
		task := mustTask(t, c, id)
		if task.Status != want {
			t.Errorf("status: got %s, want %s", task.Status, want)
		}
	}

	check("TODO")
	if r := c.Command("operations.task.start", map[string]any{"id": id}); !r.Success {
		t.Fatalf("start: %+v", r.Error)
	}
	check("IN_PROGRESS")
	if r := c.Command("operations.task.complete", map[string]any{"id": id}); !r.Success {
		t.Fatalf("complete: %+v", r.Error)
	}
	check("DONE")
}

func TestE2E_Task_Assign(t *testing.T) {
	c := newClient(t, true)

	id := createTask(t, c, "Назначаемая", nil)

	assignEnv := c.Command("operations.task.assign", map[string]any{
		"id":      id,
		"user_id": "11111111-1111-1111-1111-111111111111",
	})
	if !assignEnv.Success {
		t.Fatalf("assign_task: %+v", assignEnv.Error)
	}
}

func TestE2E_Task_List(t *testing.T) {
	c := newClient(t, false)

	for _, title := range []string{"Задача 1", "Задача 2", "Задача 3"} {
		createTask(t, c, title, nil)
	}

	listEnv := c.Query("operations.task.list", map[string]any{})
	if !listEnv.Success {
		t.Fatalf("list_tasks: %+v", listEnv.Error)
	}
	var tasks []taskDTO
	json.Unmarshal(listEnv.Data, &tasks)
	if len(tasks) != 3 {
		t.Errorf("expected 3 tasks, got %d", len(tasks))
	}
}

// --- Security ---

func TestE2E_Task_Unauthorized_Returns401(t *testing.T) {
	c := e2e.NewClient(t, "all")

	status, env := c.PostWithoutAuth("/api/commands/operations.task.create", map[string]any{
		"title":          "test",
		"operation_type": "IRRIGATED",
	})
	if status != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", status)
	}
	if env.Success {
		t.Error("expected success=false for unauthenticated request")
	}
}

// --- Isolation ---

func TestE2E_Task_IsolatedBetweenOrganizations(t *testing.T) {
	// ВАЖНО: NewClient создаёт НОВЫЙ Postgres-контейнер на каждый вызов.
	// Значит, c1 и c2 работают с разными БД — это не проверка изоляции
	// между организациями, а «разные БД».
	//
	// Для реальной проверки изоляции нужен общий TestDB + NewClientWithDB.
	// Пока — оставляем как smoke «два клиента не видят друг друга».
	c1 := e2e.NewClient(t, "all")
	c1.SetupOrg(t, "farm1@example.com", "farm1", "secret123", "Ферма 1")
	createTask(t, c1, "Задача фермы 1", nil)

	c2 := e2e.NewClient(t, "all")
	c2.SetupOrg(t, "farm2@example.com", "farm2", "secret123", "Ферма 2")

	var tasks1, tasks2 []taskDTO
	json.Unmarshal(c1.Query("operations.task.list", map[string]any{}).Data, &tasks1)
	json.Unmarshal(c2.Query("operations.task.list", map[string]any{}).Data, &tasks2)

	if len(tasks1) != 1 {
		t.Errorf("farm1: expected 1 task, got %d", len(tasks1))
	}
	if len(tasks2) != 0 {
		t.Errorf("farm2: expected 0 tasks, got %d", len(tasks2))
	}
}
