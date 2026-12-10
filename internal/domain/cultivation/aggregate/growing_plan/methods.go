package growingplan

import "time"

// AddStage добавляет этап. Order должен быть уникален.
func (p *GrowingPlan) AddStage(stage Stage) error {
	if err := stage.Validate(); err != nil {
		return err
	}
	for _, s := range p.Stages {
		if s.Order == stage.Order {
			return ErrStageOrderConflict
		}
		if s.ID == stage.ID {
			return ErrStageIDConflict
		}
	}
	stage.SetID(len(p.Stages) + 1)
	p.Stages = append(p.Stages, stage)
	p.UpdatedAt = time.Now()
	p.Recalculate()
	p.AddEvent(NewStageAdded(p.ID, stage.ID))
	return nil
}

// UpdateStage заменяет этап по ID.
func (p *GrowingPlan) UpdateStage(stage Stage) error {
	if err := stage.Validate(); err != nil {
		return err
	}
	for i, s := range p.Stages {
		if s.ID == stage.ID {
			p.Stages[i] = stage
			p.UpdatedAt = time.Now()
			p.Recalculate()
			p.AddEvent(NewStageUpdated(p.ID, stage.ID))
			return nil
		}
	}
	return ErrStageNotFound
}

// RemoveStage удаляет этап по ID.
func (p *GrowingPlan) RemoveStage(stageID string) error {
	for i, s := range p.Stages {
		if s.ID == stageID {
			p.Stages = append(p.Stages[:i], p.Stages[i+1:]...)
			p.UpdatedAt = time.Now()
			p.Recalculate()
			p.AddEvent(NewStageRemoved(p.ID, stageID))
			return nil
		}
	}
	return ErrStageNotFound
}

// Recalculate пересчитывает EstimatedDurationDays из Stages.
// EstimatedCost пока не считаем (нужны AreaM2/Count из Batch).
func (p *GrowingPlan) Recalculate() {
	var maxEnd int
	for _, s := range p.Stages {
		end := 0
		if s.OffsetDays != nil {
			end = *s.OffsetDays
		}
		if s.DurationDays != nil {
			end += *s.DurationDays
		}
		if end > maxEnd {
			maxEnd = end
		}
	}
	if maxEnd > 0 {
		p.EstimatedDurationDays = &maxEnd
	} else {
		p.EstimatedDurationDays = nil
	}
	p.UpdatedAt = time.Now()
}

// Archive помечает план архивным. Идемпотентен.
func (p *GrowingPlan) Archive() error {
	if p.ArchivedAt != nil {
		return ErrAlreadyArchived
	}
	now := time.Now()
	p.ArchivedAt = &now
	p.UpdatedAt = now
	p.AddEvent(NewPlanArchived(p.ID))
	return nil
}
