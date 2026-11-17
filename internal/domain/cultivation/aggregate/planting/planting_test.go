package planting_test

import (
	"testing"
	"time"

	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/growing_plan"
	pl "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/planting"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

var (
	ownerID = vo.NewID()
	unitID  = vo.NewID()
	itemID  = vo.NewID()
)

func newPlanting(t *testing.T) *pl.Planting {
	t.Helper()
	p, err := pl.New(ownerID, unitID, itemID, nil, nil, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	p.PullEvents()
	return p
}

func TestNew_Defaults(t *testing.T) {
	p, err := pl.New(ownerID, unitID, itemID, nil, nil, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if p.Status != pl.PlantingPlanned {
		t.Errorf("Status: got %s, want planned", p.Status)
	}
	if p.PlantedAt != nil {
		t.Error("PlantedAt should be nil")
	}
	events := p.PullEvents()
	if len(events) != 1 || events[0].EventType() != pl.EventPlanned {
		t.Fatalf("expected EventPlanned, got %v", events)
	}
}

func TestNew_Validation(t *testing.T) {
	if _, err := pl.New("", unitID, itemID, nil, nil, nil); err != pl.ErrOwnerRequired {
		t.Errorf("owner: got %v", err)
	}
	if _, err := pl.New(ownerID, "", itemID, nil, nil, nil); err != pl.ErrUnitRequired {
		t.Errorf("unit: got %v", err)
	}
	if _, err := pl.New(ownerID, unitID, "", nil, nil, nil); err != pl.ErrItemRequired {
		t.Errorf("item: got %v", err)
	}
}

func TestApplyPlan_CopiesStages(t *testing.T) {
	plan, _ := gp.New(ownerID, itemID, nil, "План")
	off, dur := 0, 5
	_ = plan.AddStage(gp.Stage{
		ID: "s1", Order: 1, Type: gp.StagePreparation, Name: "Подготовка",
		OffsetDays: &off, DurationDays: &dur,
		Operations: []gp.Operation{
			{ID: "o1", Name: "Перекопать", Resources: []gp.Resource{
				{Type: gp.ResourceWater, Name: "Вода", Amount: 5, Unit: "л", PerArea: true},
			}},
		},
	})

	p := newPlanting(t)
	p.ApplyPlan(plan)

	if p.PlanID == nil || *p.PlanID != plan.ID {
		t.Error("PlanID not set")
	}
	if len(p.Stages) != 1 || p.Stages[0].ID != "s1" {
		t.Errorf("Stages: got %+v", p.Stages)
	}
	if len(p.Stages[0].Operations) != 1 || p.Stages[0].Operations[0].Name != "Перекопать" {
		t.Errorf("Operations: got %+v", p.Stages[0].Operations)
	}
}

func TestApplyPlan_Nil_Noop(t *testing.T) {
	p := newPlanting(t)
	p.ApplyPlan(nil)
	if p.PlanID != nil || len(p.Stages) != 0 {
		t.Error("nil plan should not change Planting")
	}
}

func TestStart_SetsPlantedAt(t *testing.T) {
	p := newPlanting(t)
	if err := p.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if p.Status != pl.PlantingGrowing {
		t.Errorf("Status: got %s", p.Status)
	}
	if p.PlantedAt == nil {
		t.Error("PlantedAt should be set")
	}
	events := p.PullEvents()
	if len(events) != 1 || events[0].EventType() != pl.EventStarted {
		t.Fatalf("expected EventStarted, got %v", events)
	}
}

func TestStart_AlreadyGrowing_Error(t *testing.T) {
	p := newPlanting(t)
	_ = p.Start()
	if err := p.Start(); err != pl.ErrInvalidTransition {
		t.Errorf("got %v, want ErrInvalidTransition", err)
	}
}

func TestStatusFlow_PlannedGrowingFruitingHarvestingCompleted(t *testing.T) {
	p := newPlanting(t)
	if err := p.Start(); err != nil {
		t.Fatal(err)
	}
	if err := p.SetFruiting(); err != nil {
		t.Fatal(err)
	}
	if err := p.StartHarvesting(); err != nil {
		t.Fatal(err)
	}
	if err := p.Complete(); err != nil {
		t.Fatal(err)
	}
	if p.Status != pl.PlantingCompleted {
		t.Errorf("Status: got %s", p.Status)
	}
	if p.CompletedAt == nil {
		t.Error("CompletedAt should be set")
	}
}

func TestStartHarvesting_FromGrowing_Ok(t *testing.T) {
	p := newPlanting(t)
	_ = p.Start()
	if err := p.StartHarvesting(); err != nil {
		t.Errorf("got %v", err)
	}
}

func TestFail_FromAnyActive(t *testing.T) {
	p := newPlanting(t)
	_ = p.Start()
	if err := p.Fail(); err != nil {
		t.Fatal(err)
	}
	if p.Status != pl.PlantingFailed {
		t.Errorf("Status: got %s", p.Status)
	}
}

func TestArchive_Twice_Error(t *testing.T) {
	p := newPlanting(t)
	_ = p.Archive()
	if err := p.Archive(); err != pl.ErrAlreadyArchived {
		t.Errorf("got %v", err)
	}
}

func TestSetSpacing_Invalid(t *testing.T) {
	p := newPlanting(t)
	neg := -1.0
	if err := p.SetSpacing(&pl.Spacing{DepthCM: &neg}); err != pl.ErrInvalidSpacing {
		t.Errorf("got %v", err)
	}
}

func TestSetQuantity_Invalid(t *testing.T) {
	p := newPlanting(t)
	neg := -5
	if err := p.SetQuantity(&neg, nil, nil, nil); err != pl.ErrInvalidQuantity {
		t.Errorf("got %v", err)
	}
}

func TestComplete_FromPlanned_Error(t *testing.T) {
	p := newPlanting(t)
	if err := p.Complete(); err != pl.ErrInvalidTransition {
		t.Errorf("got %v", err)
	}
}

func TestPlantedAt_PastDate_NoChangeOnStart(t *testing.T) {
	past := time.Now().Add(-24 * time.Hour)
	p, _ := pl.New(ownerID, unitID, itemID, nil, nil, &past)
	_ = p.Start()
	if p.PlantedAt == nil || !p.PlantedAt.Equal(past) {
		t.Error("PlantedAt should stay as past date")
	}
}
