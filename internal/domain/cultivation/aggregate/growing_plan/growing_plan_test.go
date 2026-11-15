package growingplan_test

import (
	"testing"

	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/growing_plan"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

var (
	ownerID = vo.NewID()
	itemID  = vo.NewID()
)

func newPlan(t *testing.T) *gp.GrowingPlan {
	t.Helper()
	p, err := gp.New(ownerID, itemID, nil, "Морковь — обычный план")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	p.PullEvents()
	return p
}

// --- New ---

func TestNew_Defaults(t *testing.T) {
	p, err := gp.New(ownerID, itemID, nil, "Морковь")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if p.ID.IsZero() {
		t.Error("ID should be set")
	}
	if p.OwnerID != ownerID {
		t.Errorf("OwnerID: got %s, want %s", p.OwnerID, ownerID)
	}
	if p.CultivatedItemID != itemID {
		t.Errorf("ItemID: got %s, want %s", p.CultivatedItemID, itemID)
	}
	if len(p.Stages) != 0 {
		t.Errorf("Stages: got %d, want 0", len(p.Stages))
	}
	if p.Metadata == nil {
		t.Error("Metadata should be initialized")
	}
	events := p.PullEvents()
	if len(events) != 1 || events[0].EventType() != gp.EventPlanCreated {
		t.Fatalf("expected 1 EventPlanCreated, got %v", events)
	}
}

func TestNew_Validation(t *testing.T) {
	cases := []struct {
		name     string
		owner    vo.ID
		item     vo.ID
		planName string
		wantErr  error
	}{
		{"empty owner", "", itemID, "X", gp.ErrOwnerRequired},
		{"empty item", ownerID, "", "X", gp.ErrItemRequired},
		{"empty name", ownerID, itemID, "", gp.ErrNameRequired},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := gp.New(c.owner, c.item, nil, c.planName)
			if err != c.wantErr {
				t.Errorf("got %v, want %v", err, c.wantErr)
			}
		})
	}
}

// --- AddStage ---

func validStage(id string, order int) gp.Stage {
	return gp.Stage{
		ID:    id,
		Order: order,
		Type:  gp.StagePreparation,
		Name:  "Подготовка",
	}
}

func TestAddStage_OK(t *testing.T) {
	p := newPlan(t)
	if err := p.AddStage(validStage("s1", 1)); err != nil {
		t.Fatalf("AddStage: %v", err)
	}
	if len(p.Stages) != 1 {
		t.Errorf("Stages: got %d, want 1", len(p.Stages))
	}
}

func TestAddStage_OrderConflict(t *testing.T) {
	p := newPlan(t)
	_ = p.AddStage(validStage("s1", 1))
	err := p.AddStage(validStage("s2", 1))
	if err != gp.ErrStageOrderConflict {
		t.Errorf("got %v, want %v", err, gp.ErrStageOrderConflict)
	}
}

func TestAddStage_IDConflict(t *testing.T) {
	p := newPlan(t)
	_ = p.AddStage(validStage("s1", 1))
	err := p.AddStage(validStage("s1", 2))
	if err != gp.ErrStageIDConflict {
		t.Errorf("got %v, want %v", err, gp.ErrStageIDConflict)
	}
}

func TestAddStage_InvalidStage(t *testing.T) {
	p := newPlan(t)
	err := p.AddStage(gp.Stage{ID: "", Order: 1, Type: gp.StagePreparation, Name: "X"})
	if err != gp.ErrStageIDRequired {
		t.Errorf("got %v, want %v", err, gp.ErrStageIDRequired)
	}
}

// --- UpdateStage ---

func TestUpdateStage_OK(t *testing.T) {
	p := newPlan(t)
	_ = p.AddStage(validStage("s1", 1))
	p.PullEvents()

	st := validStage("s1", 1)
	st.Name = "Обновлён"
	if err := p.UpdateStage(st); err != nil {
		t.Fatalf("UpdateStage: %v", err)
	}
	if p.Stages[0].Name != "Обновлён" {
		t.Errorf("Name: got %s", p.Stages[0].Name)
	}
	events := p.PullEvents()
	if len(events) != 1 || events[0].EventType() != gp.EventStageUpdated {
		t.Fatalf("expected EventStageUpdated, got %v", events)
	}
}

func TestUpdateStage_NotFound(t *testing.T) {
	p := newPlan(t)
	err := p.UpdateStage(validStage("missing", 1))
	if err != gp.ErrStageNotFound {
		t.Errorf("got %v, want %v", err, gp.ErrStageNotFound)
	}
}

// --- RemoveStage ---

func TestRemoveStage_OK(t *testing.T) {
	p := newPlan(t)
	_ = p.AddStage(validStage("s1", 1))
	_ = p.AddStage(validStage("s2", 2))
	p.PullEvents()

	if err := p.RemoveStage("s1"); err != nil {
		t.Fatalf("RemoveStage: %v", err)
	}
	if len(p.Stages) != 1 || p.Stages[0].ID != "s2" {
		t.Errorf("Stages: got %+v", p.Stages)
	}
	events := p.PullEvents()
	if len(events) != 1 || events[0].EventType() != gp.EventStageRemoved {
		t.Fatalf("expected EventStageRemoved, got %v", events)
	}
}

func TestRemoveStage_NotFound(t *testing.T) {
	p := newPlan(t)
	if err := p.RemoveStage("missing"); err != gp.ErrStageNotFound {
		t.Errorf("got %v, want %v", err, gp.ErrStageNotFound)
	}
}

// --- Recalculate ---

func TestRecalculate_DurationFromStages(t *testing.T) {
	p := newPlan(t)

	offset0, dur5 := 0, 5
	offset10, dur20 := 10, 20
	_ = p.AddStage(gp.Stage{ID: "s1", Order: 1, Type: gp.StagePreparation, Name: "A", OffsetDays: &offset0, DurationDays: &dur5})
	_ = p.AddStage(gp.Stage{ID: "s2", Order: 2, Type: gp.StageCare, Name: "B", OffsetDays: &offset10, DurationDays: &dur20})

	// AddStage вызывает Recalculate автоматически
	if p.EstimatedDurationDays == nil || *p.EstimatedDurationDays != 30 {
		t.Errorf("EstimatedDurationDays: got %v, want 30", p.EstimatedDurationDays)
	}
}

func TestRecalculate_NoDuration(t *testing.T) {
	p := newPlan(t)
	_ = p.AddStage(validStage("s1", 1)) // без Offset/Duration
	if p.EstimatedDurationDays != nil {
		t.Errorf("EstimatedDurationDays: got %v, want nil", *p.EstimatedDurationDays)
	}
}

func TestRecalculate_UpdateStage(t *testing.T) {
	p := newPlan(t)
	offset0, dur5 := 0, 5
	_ = p.AddStage(gp.Stage{ID: "s1", Order: 1, Type: gp.StagePreparation, Name: "A", OffsetDays: &offset0, DurationDays: &dur5})

	newDur := 15
	_ = p.UpdateStage(gp.Stage{ID: "s1", Order: 1, Type: gp.StagePreparation, Name: "A", OffsetDays: &offset0, DurationDays: &newDur})

	if p.EstimatedDurationDays == nil || *p.EstimatedDurationDays != 15 {
		t.Errorf("EstimatedDurationDays: got %v, want 15", p.EstimatedDurationDays)
	}
}

// --- Archive ---

func TestArchive_OK(t *testing.T) {
	p := newPlan(t)
	if err := p.Archive(); err != nil {
		t.Fatalf("Archive: %v", err)
	}
	if p.ArchivedAt == nil {
		t.Error("ArchivedAt should be set")
	}
	events := p.PullEvents()
	if len(events) != 1 || events[0].EventType() != gp.EventPlanArchived {
		t.Fatalf("expected EventPlanArchived, got %v", events)
	}
}

func TestArchive_Twice_ReturnsError(t *testing.T) {
	p := newPlan(t)
	_ = p.Archive()
	if err := p.Archive(); err != gp.ErrAlreadyArchived {
		t.Errorf("got %v, want %v", err, gp.ErrAlreadyArchived)
	}
}
