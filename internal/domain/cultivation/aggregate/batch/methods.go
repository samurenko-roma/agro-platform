package batch

import (
	"time"

	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/growing_plan"
)

// ApplyPlan копирует Stages из GrowingPlan (снапшот на момент создания)
// и запоминает PlanID. Не меняет Stages, если план не задан.
func (p *Batch) ApplyPlan(plan *gp.GrowingPlan) {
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
func (p *Batch) SetSpacing(s *Spacing) error {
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
func (p *Batch) SetQuantity(seedsCount *int, seedsWeightG *float64, count *int, areaM2 *float64) error {
	if seedsCount != nil && *seedsCount < 0 {
		return ErrInvalidQuantity
	}
	if seedsWeightG != nil && *seedsWeightG < 0 {
		return ErrInvalidQuantity
	}
	if count != nil && *count < 0 {
		return ErrInvalidQuantity
	}
	if areaM2 != nil && *areaM2 < 0 {
		return ErrInvalidQuantity
	}
	p.SeedsCount = seedsCount
	p.SeedsWeightG = seedsWeightG
	p.Count = count
	p.AreaM2 = areaM2
	p.UpdatedAt = time.Now()
	return nil
}

func (p *Batch) Start() error {
	if p.ArchivedAt != nil {
		return ErrArchived
	}
	if p.Status != BatchPlanned {
		return ErrInvalidTransition
	}
	now := time.Now()
	if p.StartedAt == nil {
		p.StartedAt = &now
	}
	p.Status = BatchGrowing
	p.UpdatedAt = now
	p.AddEvent(NewStarted(p.ID, p.ProductionUnitID, p.OwnerID, p.Stages)) // ← Stages
	return nil
}

func (p *Batch) SetFruiting() error {
	if p.ArchivedAt != nil {
		return ErrArchived
	}
	if p.Status != BatchGrowing {
		return ErrInvalidTransition
	}
	p.Status = BatchFruiting
	p.UpdatedAt = time.Now()
	p.AddEvent(NewFruiting(p.ID, p.ProductionUnitID, p.OwnerID))
	return nil
}

func (p *Batch) StartHarvesting() error {
	if p.ArchivedAt != nil {
		return ErrArchived
	}
	if p.Status == BatchHarvesting {
		return nil
	}
	if p.Status != BatchFruiting && p.Status != BatchGrowing {
		return ErrInvalidTransition
	}
	now := time.Now()
	if p.ActualHarvestAt == nil {
		p.ActualHarvestAt = &now
	}
	p.Status = BatchHarvesting
	p.UpdatedAt = now
	p.AddEvent(NewHarvesting(p.ID, p.ProductionUnitID, p.OwnerID))
	return nil
}

func (p *Batch) Complete() error {
	if p.ArchivedAt != nil {
		return ErrArchived
	}
	if p.Status != BatchHarvesting && p.Status != BatchFruiting && p.Status != BatchGrowing {
		return ErrInvalidTransition
	}
	now := time.Now()
	p.Status = BatchCompleted
	p.CompletedAt = &now
	p.UpdatedAt = now
	p.AddEvent(NewCompleted(p.ID, p.ProductionUnitID, p.OwnerID))
	return nil
}

func (p *Batch) Fail() error {
	if p.ArchivedAt != nil {
		return ErrArchived
	}
	if p.Status.IsTerminal() || p.Status == BatchArchived {
		return ErrInvalidTransition
	}
	now := time.Now()
	p.Status = BatchFailed
	p.CompletedAt = &now
	p.UpdatedAt = now
	p.AddEvent(NewFailed(p.ID, p.ProductionUnitID, p.OwnerID))
	return nil
}

// Archive помечает архивным. Идемпотентно.
func (p *Batch) Archive() error {
	if p.ArchivedAt != nil {
		return ErrAlreadyArchived
	}
	now := time.Now()
	p.ArchivedAt = &now
	p.UpdatedAt = now
	p.AddEvent(NewArchived(p.ID))
	return nil
}

func (p *Batch) Harvest(weightKG float64, count *int, quality *string) error {
	if p.ArchivedAt != nil {
		return ErrArchived
	}
	if p.Status != BatchGrowing && p.Status != BatchFruiting && p.Status != BatchHarvesting {
		return ErrInvalidTransition
	}
	now := time.Now()
	if p.HarvestedWeightKG == nil {
		p.HarvestedWeightKG = new(float64)
	}
	*p.HarvestedWeightKG += weightKG
	if count != nil {
		if p.HarvestedCount == nil {
			p.HarvestedCount = new(int)
		}
		*p.HarvestedCount += *count
	}
	p.UpdatedAt = now
	p.AddEvent(NewHarvested(p.ID, p.ProductionUnitID, p.OwnerID, weightKG, count, quality, now))
	return nil
}
