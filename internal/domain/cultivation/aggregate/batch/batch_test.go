package batch_test

import (
	"testing"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/growing_plan"
	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

var (
	ownerID = vo.NewID()
	unitID  = vo.NewID()
	itemID  = vo.NewID()
)

// domain/cultivation/aggregate/batch/events_test.go

func TestEventRegistry_AllBatchEventsRegistered(t *testing.T) {
	cases := []struct {
		eventType string
		check     func(t *testing.T, e ev.DomainEvent)
	}{
		{
			batch.EventPlanned,
			func(t *testing.T, e ev.DomainEvent) {
				if _, ok := e.(*batch.Planned); !ok {
					t.Errorf("expected *Planned, got %T", e)
				}
			},
		},
		{
			batch.EventStarted,
			func(t *testing.T, e ev.DomainEvent) {
				if _, ok := e.(*batch.Started); !ok {
					t.Errorf("expected *Started, got %T", e)
				}
			},
		},
		{
			batch.EventFruiting,
			func(t *testing.T, e ev.DomainEvent) {
				if _, ok := e.(*batch.Fruiting); !ok {
					t.Errorf("expected *Fruiting, got %T", e)
				}
			},
		},
		{
			batch.EventHarvesting,
			func(t *testing.T, e ev.DomainEvent) {
				if _, ok := e.(*batch.Harvesting); !ok {
					t.Errorf("expected *Harvesting, got %T", e)
				}
			},
		},
		{
			batch.EventCompleted,
			func(t *testing.T, e ev.DomainEvent) {
				if _, ok := e.(*batch.Completed); !ok {
					t.Errorf("expected *Completed, got %T", e)
				}
			},
		},
		{
			batch.EventFailed,
			func(t *testing.T, e ev.DomainEvent) {
				if _, ok := e.(*batch.Failed); !ok {
					t.Errorf("expected *Failed, got %T", e)
				}
			},
		},
		{
			batch.EventArchived,
			func(t *testing.T, e ev.DomainEvent) {
				if _, ok := e.(*batch.Archived); !ok {
					t.Errorf("expected *Archived, got %T", e)
				}
			},
		},
		{
			batch.EventHarvested,
			func(t *testing.T, e ev.DomainEvent) {
				if _, ok := e.(*batch.Harvested); !ok {
					t.Errorf("expected *Harvested, got %T", e)
				}
			},
		},
	}

	for _, c := range cases {
		t.Run(c.eventType, func(t *testing.T) {
			e, ok := ev.NewFromType(c.eventType)
			if !ok {
				t.Fatalf("event %s not registered", c.eventType)
			}
			c.check(t, e)
		})
	}
}

func newBatch(t *testing.T) *batch.Batch {
	t.Helper()
	p, err := batch.New(ownerID, unitID, itemID, nil, nil, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	p.PullEvents()
	return p
}

func TestNew_Defaults(t *testing.T) {
	p, err := batch.New(ownerID, unitID, itemID, nil, nil, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if p.Status != batch.BatchPlanned {
		t.Errorf("Status: got %s, want planned", p.Status)
	}
	if p.StartedAt != nil {
		t.Error("PlantedAt should be nil")
	}
	events := p.PullEvents()
	if len(events) != 1 || events[0].EventType() != batch.EventPlanned {
		t.Fatalf("expected EventPlanned, got %v", events)
	}
}

func TestNew_Validation(t *testing.T) {
	if _, err := batch.New("", unitID, itemID, nil, nil, nil); err != batch.ErrOwnerRequired {
		t.Errorf("owner: got %v", err)
	}
	if _, err := batch.New(ownerID, "", itemID, nil, nil, nil); err != batch.ErrUnitRequired {
		t.Errorf("unit: got %v", err)
	}
	if _, err := batch.New(ownerID, unitID, "", nil, nil, nil); err != batch.ErrItemRequired {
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

	p := newBatch(t)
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
	p := newBatch(t)
	p.ApplyPlan(nil)
	if p.PlanID != nil || len(p.Stages) != 0 {
		t.Error("nil plan should not change Batch")
	}
}

func TestStart_SetsPlantedAt(t *testing.T) {
	p := newBatch(t)
	if err := p.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if p.Status != batch.BatchGrowing {
		t.Errorf("Status: got %s", p.Status)
	}
	if p.StartedAt == nil {
		t.Error("PlantedAt should be set")
	}
	events := p.PullEvents()
	if len(events) != 1 || events[0].EventType() != batch.EventStarted {
		t.Fatalf("expected EventStarted, got %v", events)
	}
}

func TestStart_AlreadyGrowing_Error(t *testing.T) {
	p := newBatch(t)
	_ = p.Start()
	if err := p.Start(); err != batch.ErrInvalidTransition {
		t.Errorf("got %v, want ErrInvalidTransition", err)
	}
}

func TestStatusFlow_PlannedGrowingFruitingHarvestingCompleted(t *testing.T) {
	p := newBatch(t)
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
	if p.Status != batch.BatchCompleted {
		t.Errorf("Status: got %s", p.Status)
	}
	if p.CompletedAt == nil {
		t.Error("CompletedAt should be set")
	}
}

func TestStartHarvesting_FromGrowing_Ok(t *testing.T) {
	p := newBatch(t)
	_ = p.Start()
	if err := p.StartHarvesting(); err != nil {
		t.Errorf("got %v", err)
	}
}

func TestFail_FromAnyActive(t *testing.T) {
	p := newBatch(t)
	_ = p.Start()
	if err := p.Fail(); err != nil {
		t.Fatal(err)
	}
	if p.Status != batch.BatchFailed {
		t.Errorf("Status: got %s", p.Status)
	}
}

func TestArchive_Twice_Error(t *testing.T) {
	p := newBatch(t)
	_ = p.Archive()
	if err := p.Archive(); err != batch.ErrAlreadyArchived {
		t.Errorf("got %v", err)
	}
}

func TestSetSpacing_Invalid(t *testing.T) {
	p := newBatch(t)
	neg := -1.0
	if err := p.SetSpacing(&batch.Spacing{DepthCM: &neg}); err != batch.ErrInvalidSpacing {
		t.Errorf("got %v", err)
	}
}

func TestSetQuantity_Invalid(t *testing.T) {
	p := newBatch(t)
	neg := -5
	if err := p.SetQuantity(&neg, nil, nil, nil); err != batch.ErrInvalidQuantity {
		t.Errorf("got %v", err)
	}
}

func TestComplete_FromPlanned_Error(t *testing.T) {
	p := newBatch(t)
	if err := p.Complete(); err != batch.ErrInvalidTransition {
		t.Errorf("got %v", err)
	}
}

func TestPlantedAt_PastDate_NoChangeOnStart(t *testing.T) {
	past := time.Now().Add(-24 * time.Hour)
	p, _ := batch.New(ownerID, unitID, itemID, nil, nil, &past)
	_ = p.Start()
	if p.StartedAt == nil || !p.StartedAt.Equal(past) {
		t.Error("PlantedAt should stay as past date")
	}
}
