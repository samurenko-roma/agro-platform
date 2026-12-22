package batch

import (
	"time"

	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/growing_plan"
)

// ApplyPlan копирует Stages из GrowingPlan (снапшот на момент создания)
// и запоминает PlanID. Не меняет Stages, если план не задан.
func (b *Batch) ApplyPlan(plan *gp.GrowingPlan) {
	if plan == nil {
		return
	}
	b.PlanID = &plan.ID
	b.Stages = make([]Stage, 0, len(plan.Stages))
	for _, s := range plan.Stages {
		b.Stages = append(b.Stages, stageFromPlan(s))
	}
	b.UpdatedAt = time.Now()
}

// UpdateGDD — обновляет кэш GDD и прогноз сбора.
// Вызывается из GDDService (роут или крон).
func (b *Batch) UpdateGDD(accumulated float64) {
	now := time.Now()
	b.AccumulatedGDD = &accumulated
	b.LastGDDCalcAt = &now
	b.UpdatedAt = now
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
func (b *Batch) SetSpacing(s *Spacing) error {
	if s != nil {
		if err := s.Validate(); err != nil {
			return err
		}
	}
	b.Spacing = s
	b.UpdatedAt = time.Now()
	return nil
}

// SetQuantity задаёт количество (семена/растения) и площадь.
func (b *Batch) SetQuantity(seedsCount *int, seedsWeightG *float64, count *int, areaM2 *float64) error {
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
	b.SeedsCount = seedsCount
	b.SeedsWeightG = seedsWeightG
	b.Count = count
	b.AreaM2 = areaM2
	b.UpdatedAt = time.Now()
	return nil
}

func (b *Batch) Start() error {
	if b.ArchivedAt != nil {
		return ErrArchived
	}
	if b.Status != BatchPlanned {
		return ErrInvalidTransition
	}
	now := time.Now()
	if b.StartedAt == nil {
		b.StartedAt = &now
	}
	b.Status = BatchGrowing
	b.UpdatedAt = now
	b.AddEvent(NewStarted(b.ID, b.ProductionUnitID, b.OwnerID, b.Stages)) // ← Stages
	return nil
}

func (b *Batch) SetFruiting() error {
	if b.ArchivedAt != nil {
		return ErrArchived
	}
	if b.Status != BatchGrowing {
		return ErrInvalidTransition
	}
	b.Status = BatchFruiting
	b.UpdatedAt = time.Now()
	b.AddEvent(NewFruiting(b.ID, b.ProductionUnitID, b.OwnerID))
	return nil
}

func (b *Batch) StartHarvesting() error {
	if b.ArchivedAt != nil {
		return ErrArchived
	}
	if b.Status == BatchHarvesting {
		return nil
	}
	if b.Status != BatchFruiting && b.Status != BatchGrowing {
		return ErrInvalidTransition
	}
	now := time.Now()
	if b.ActualHarvestAt == nil {
		b.ActualHarvestAt = &now
	}
	b.Status = BatchHarvesting
	b.UpdatedAt = now
	b.AddEvent(NewHarvesting(b.ID, b.ProductionUnitID, b.OwnerID))
	return nil
}

func (b *Batch) Complete() error {
	if b.ArchivedAt != nil {
		return ErrArchived
	}
	if b.Status != BatchHarvesting && b.Status != BatchFruiting && b.Status != BatchGrowing {
		return ErrInvalidTransition
	}
	now := time.Now()
	b.Status = BatchCompleted
	b.CompletedAt = &now
	b.UpdatedAt = now
	b.AddEvent(NewCompleted(b.ID, b.ProductionUnitID, b.OwnerID))
	return nil
}

func (b *Batch) Fail() error {
	if b.ArchivedAt != nil {
		return ErrArchived
	}
	if b.Status.IsTerminal() || b.Status == BatchArchived {
		return ErrInvalidTransition
	}
	now := time.Now()
	b.Status = BatchFailed
	b.CompletedAt = &now
	b.UpdatedAt = now
	b.AddEvent(NewFailed(b.ID, b.ProductionUnitID, b.OwnerID))
	return nil
}

// Archive помечает архивным. Идемпотентно.
func (b *Batch) Archive() error {
	if b.ArchivedAt != nil {
		return ErrAlreadyArchived
	}
	now := time.Now()
	b.ArchivedAt = &now
	b.UpdatedAt = now
	b.AddEvent(NewArchived(b.ID))
	return nil
}

func (b *Batch) Harvest(weightKG float64, count *int, quality *string) error {
	if b.ArchivedAt != nil {
		return ErrArchived
	}
	if b.Status != BatchGrowing && b.Status != BatchFruiting && b.Status != BatchHarvesting {
		return ErrInvalidTransition
	}
	now := time.Now()
	if b.HarvestedWeightKG == nil {
		b.HarvestedWeightKG = new(float64)
	}
	*b.HarvestedWeightKG += weightKG
	if count != nil {
		if b.HarvestedCount == nil {
			b.HarvestedCount = new(int)
		}
		*b.HarvestedCount += *count
	}
	b.UpdatedAt = now
	b.AddEvent(NewHarvested(b.ID, b.ProductionUnitID, b.OwnerID, weightKG, count, quality, now))
	return nil
}

func (b *Batch) IsPlanned() bool {
	return !b.HasStarted()
}

func (b *Batch) HasStarted() bool {
	return b.StartedAt != nil && b.Status != BatchPlanned
}
