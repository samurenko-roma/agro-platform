package growingplan_test

import (
	"testing"

	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/growing_plan"
)

func ptr[T any](v T) *T { return &v }

func TestStage_Validate_OK(t *testing.T) {
	s := gp.Stage{
		ID: "s1", Order: 1, Type: gp.StagePreparation, Name: "Подготовка",
		OffsetDays: ptr(0), DurationDays: ptr(5),
		Operations: []gp.Operation{
			{
				ID: "o1", Name: "Внести золу",
				Resources: []gp.Resource{
					{Type: gp.ResourceSoilAmendment, Name: "Зола", Amount: 1, Unit: "л", PerArea: true},
				},
			},
		},
	}
	if err := s.Validate(); err != nil {
		t.Errorf("unexpected: %v", err)
	}
}

func TestStage_Validate_InvalidType(t *testing.T) {
	s := gp.Stage{ID: "s1", Order: 1, Type: "UNKNOWN", Name: "X"}
	if err := s.Validate(); err != gp.ErrInvalidStageType {
		t.Errorf("got %v, want %v", err, gp.ErrInvalidStageType)
	}
}

func TestStage_Validate_NegativeOffset(t *testing.T) {
	s := gp.Stage{ID: "s1", Order: 1, Type: gp.StageCare, Name: "X", OffsetDays: ptr(-1)}
	if err := s.Validate(); err != gp.ErrInvalidStageOffset {
		t.Errorf("got %v, want %v", err, gp.ErrInvalidStageOffset)
	}
}

func TestOperation_Validate_RecurrenceInvalid(t *testing.T) {
	o := gp.Operation{
		ID: "o1", Name: "Полив",
		Recurrence: &gp.Recurrence{EveryDays: 0},
	}
	if err := o.Validate(); err != gp.ErrInvalidRecurrence {
		t.Errorf("got %v, want %v", err, gp.ErrInvalidRecurrence)
	}
}

func TestResource_Validate(t *testing.T) {
	cases := []struct {
		name string
		r    gp.Resource
		want error
	}{
		{"ok", gp.Resource{Type: gp.ResourceWater, Name: "Вода", Amount: 5, Unit: "л"}, nil},
		{"bad type", gp.Resource{Type: "X", Name: "Вода", Unit: "л"}, gp.ErrInvalidResourceType},
		{"empty name", gp.Resource{Type: gp.ResourceWater, Unit: "л"}, gp.ErrResourceNameRequired},
		{"negative amount", gp.Resource{Type: gp.ResourceWater, Name: "Вода", Amount: -1, Unit: "л"}, gp.ErrInvalidResourceAmount},
		{"empty unit", gp.Resource{Type: gp.ResourceWater, Name: "Вода"}, gp.ErrResourceUnitRequired},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := c.r.Validate(); err != c.want {
				t.Errorf("got %v, want %v", err, c.want)
			}
		})
	}
}
