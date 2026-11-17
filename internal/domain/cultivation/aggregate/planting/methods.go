package planting

import (
	"time"

	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/growing_plan"
)

// ApplyPlan копирует Stages из GrowingPlan (снапшот на момент создания)
// и запоминает PlanID. Не меняет Stages, если план не задан.
func (p *Planting) ApplyPlan(plan *gp.GrowingPlan) {
	if plan == nil {
		return
	}
	p.PlanID = &plan.ID
	p.Stages = make([]Stage, 0, len(plan.Stages))
	for _, s := range plan.Stages {
		p.Stages = append(p.Stages, stageFromPlan(s))
	}
	p.UpdatedAt = time.Now()
}

func stageFromPlan(s gp.Stage) Stage {
	ops := make([]Operation, 0, len(s.Operations))
	for _, o := range s.Operations {
		var rec *Recurrence
		if o.Recurrence != nil {
			rec = &Recurrence{
				EveryDays:   o.Recurrence.EveryDays,
				TimesPerDay: o.Recurrence.TimesPerDay,
				MaxTimes:    o.Recurrence.MaxTimes,
			}
		}
		res := make([]Resource, 0, len(o.Resources))
		for _, r := range o.Resources {
			res = append(res, Resource{
				Type: string(r.Type), Name: r.Name, Amount: r.Amount,
				Unit: r.Unit, PerArea: r.PerArea,
			})
		}
		ops = append(ops, Operation{
			ID: o.ID, Name: o.Name, Description: o.Description,
			Recurrence: rec, Resources: res, Conditions: o.Conditions,
		})
	}
	return Stage{
		ID: s.ID, Order: s.Order, Type: string(s.Type), Name: s.Name,
		Description: s.Description, OffsetDays: s.OffsetDays,
		DurationDays: s.DurationDays, Operations: ops,
	}
}

// SetSpacing задаёт схему посадки.
func (p *Planting) SetSpacing(s *Spacing) error {
	if s != nil {
		if err := s.Validate(); err != nil {
			return err
		}
	}
	p.Spacing = s
	p.UpdatedAt = time.Now()
	return nil
}

// SetQuantity задаёт количество (семена/растения) и площадь.
func (p *Planting) SetQuantity(seedsCount *int, seedsWeightG *float64, plantCount *int, areaM2 *float64) error {
	if seedsCount != nil && *seedsCount < 0 {
		return ErrInvalidQuantity
	}
	if seedsWeightG != nil && *seedsWeightG < 0 {
		return ErrInvalidQuantity
	}
	if plantCount != nil && *plantCount < 0 {
		return ErrInvalidQuantity
	}
	if areaM2 != nil && *areaM2 < 0 {
		return ErrInvalidQuantity
	}
	p.SeedsCount = seedsCount
	p.SeedsWeightG = seedsWeightG
	p.PlantCount = plantCount
	p.AreaM2 = areaM2
	p.UpdatedAt = time.Now()
	return nil
}

// Start переводит planned → growing. Если PlantedAt не задан — now.
func (p *Planting) Start() error {
	if p.ArchivedAt != nil {
		return ErrArchived
	}
	if p.Status != PlantingPlanned {
		return ErrInvalidTransition
	}
	now := time.Now()
	if p.PlantedAt == nil {
		p.PlantedAt = &now
	}
	p.Status = PlantingGrowing
	p.UpdatedAt = now
	p.AddEvent(NewStarted(p.ID))
	return nil
}

// SetFruiting переводит growing → fruiting.
func (p *Planting) SetFruiting() error {
	if p.ArchivedAt != nil {
		return ErrArchived
	}
	if p.Status != PlantingGrowing {
		return ErrInvalidTransition
	}
	p.Status = PlantingFruiting
	p.UpdatedAt = time.Now()
	p.AddEvent(NewFruiting(p.ID))
	return nil
}

// StartHarvesting переводит fruiting → harvesting,
// или harvesting → harvesting (no-op), или growing → harvesting
// (если сбор начался без явной фазы плодоношения).
func (p *Planting) StartHarvesting() error {
	if p.ArchivedAt != nil {
		return ErrArchived
	}
	if p.Status == PlantingHarvesting {
		return nil
	}
	if p.Status != PlantingFruiting && p.Status != PlantingGrowing {
		return ErrInvalidTransition
	}
	now := time.Now()
	if p.ActualHarvestAt == nil {
		p.ActualHarvestAt = &now
	}
	p.Status = PlantingHarvesting
	p.UpdatedAt = now
	p.AddEvent(NewHarvesting(p.ID))
	return nil
}

// Complete переводит harvesting/fruiting/growing → completed.
func (p *Planting) Complete() error {
	if p.ArchivedAt != nil {
		return ErrArchived
	}
	if p.Status != PlantingHarvesting && p.Status != PlantingFruiting && p.Status != PlantingGrowing {
		return ErrInvalidTransition
	}
	now := time.Now()
	p.Status = PlantingCompleted
	p.CompletedAt = &now
	p.UpdatedAt = now
	p.AddEvent(NewCompleted(p.ID))
	return nil
}

// Fail переводит любой активный статус → failed.
func (p *Planting) Fail() error {
	if p.ArchivedAt != nil {
		return ErrArchived
	}
	if p.Status.IsTerminal() || p.Status == PlantingArchived {
		return ErrInvalidTransition
	}
	now := time.Now()
	p.Status = PlantingFailed
	p.CompletedAt = &now
	p.UpdatedAt = now
	p.AddEvent(NewFailed(p.ID))
	return nil
}

// Archive помечает архивным. Идемпотентно.
func (p *Planting) Archive() error {
	if p.ArchivedAt != nil {
		return ErrAlreadyArchived
	}
	now := time.Now()
	p.ArchivedAt = &now
	p.UpdatedAt = now
	p.AddEvent(NewArchived(p.ID))
	return nil
}
