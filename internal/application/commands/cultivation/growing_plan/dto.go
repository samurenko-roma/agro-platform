package growingplan

import (
	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/growing_plan"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

// --- Create ---

type CreateCommand struct {
	CultivatedItemID    vo.ID   `json:"cultivatedItemId" validate:"required"`
	CultivatedVariantID *vo.ID  `json:"cultivatedVariantId,omitempty"`
	Name                string  `json:"name" validate:"required"`
	Description         *string `json:"description,omitempty"`
}

// --- Update (метаданные плана: name/description) ---

type UpdateCommand struct {
	ID          vo.ID   `json:"id" validate:"required"`
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

// --- Stages ---

type StageDTO struct {
	ID           string         `json:"id" validate:"required"`
	Order        int            `json:"order"`
	Type         gp.StageType   `json:"type" validate:"required"`
	Name         string         `json:"name" validate:"required"`
	Description  *string        `json:"description,omitempty"`
	OffsetDays   *int           `json:"offsetDays,omitempty"`
	DurationDays *int           `json:"durationDays,omitempty"`
	Operations   []OperationDTO `json:"operations,omitempty"`
}

type OperationDTO struct {
	ID          string         `json:"id" validate:"required"`
	Name        string         `json:"name" validate:"required"`
	Description *string        `json:"description,omitempty"`
	Recurrence  *RecurrenceDTO `json:"recurrence,omitempty"`
	Resources   []ResourceDTO  `json:"resources,omitempty"`
	Conditions  *string        `json:"conditions,omitempty"`
}

type RecurrenceDTO struct {
	EveryDays int  `json:"everyDays"`
	MaxTimes  *int `json:"maxTimes,omitempty"`
}

type ResourceDTO struct {
	Type    gp.ResourceType `json:"type" validate:"required"`
	Name    string          `json:"name" validate:"required"`
	Amount  float64         `json:"amount"`
	Unit    string          `json:"unit" validate:"required"`
	PerArea bool            `json:"perArea"`
}

// --- Stage commands ---

type AddStageCommand struct {
	PlanID vo.ID    `json:"planId" validate:"required"`
	Stage  StageDTO `json:"stage" validate:"required"`
}

type UpdateStageCommand struct {
	PlanID vo.ID    `json:"planId" validate:"required"`
	Stage  StageDTO `json:"stage" validate:"required"`
}

type RemoveStageCommand struct {
	PlanID  vo.ID  `json:"planId" validate:"required"`
	StageID string `json:"stageId" validate:"required"`
}

// --- Archive ---

type ArchiveCommand struct {
	ID vo.ID `json:"id" validate:"required"`
}

// --- helpers ---

func (s StageDTO) toDomain() gp.Stage {
	ops := make([]gp.Operation, 0, len(s.Operations))
	for _, o := range s.Operations {
		ops = append(ops, o.toDomain())
	}
	return gp.Stage{
		ID:           s.ID,
		Order:        s.Order,
		Type:         s.Type,
		Name:         s.Name,
		Description:  s.Description,
		OffsetDays:   s.OffsetDays,
		DurationDays: s.DurationDays,
		Operations:   ops,
	}
}

func (o OperationDTO) toDomain() gp.Operation {
	var rec *gp.Recurrence
	if o.Recurrence != nil {
		rec = &gp.Recurrence{EveryDays: o.Recurrence.EveryDays, MaxTimes: o.Recurrence.MaxTimes}
	}
	res := make([]gp.Resource, 0, len(o.Resources))
	for _, r := range o.Resources {
		res = append(res, gp.Resource{
			Type: r.Type, Name: r.Name, Amount: r.Amount, Unit: r.Unit, PerArea: r.PerArea,
		})
	}
	return gp.Operation{
		ID: o.ID, Name: o.Name, Description: o.Description,
		Recurrence: rec, Resources: res, Conditions: o.Conditions,
	}
}
