package eventhandlers

import (
	"context"
	"fmt"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	oe "github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/operation_event"
	t "github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/task"
	"github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/timeline"
	opsrepo "github.com/samurenkoroma/agro-platform/internal/domain/operations/repository"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	opsProviders "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

// OperationsHandlers — handler'ы для очереди operations.tasks.
func OperationsHandlers(u uow.UnitOfWork) event.Handlers {
	return event.Handlers{
		batch.EventStarted:   {onBatchStarted(u)},
		t.EventTaskCompleted: {onTaskCompleted(u)},
	}
}

// onBatchStarted — создаёт задачи из снапшота Stages (batch.Started).
func onBatchStarted(u uow.UnitOfWork) event.Handler {
	return func(ctx context.Context, e event.DomainEvent) error {
		evt, ok := e.(*batch.Started)
		if !ok {
			return fmt.Errorf("unexpected event type: %T", e)
		}
		if len(evt.Stages) == 0 {
			return nil // план не применялся — задач нет
		}

		orgID, err := ctxkeys.OrgIDFromCtx(ctx)
		if err != nil {
			return err
		}

		_, err = u.Execute(ctx, opsProviders.NewOperationsProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
			op, ok := provider.(opsrepo.OperationsProvider)
			if !ok {
				return nil, repository.ErrInvalidProviderType
			}

			created := 0
			for _, stage := range evt.Stages {
				for _, o := range stage.Operations {
					for _, task := range buildTasks(orgID, evt.AggregateID(), evt.ProductionUnitID, stage, o) {
						if err := op.Tasks().Save(ctx, task); err != nil {
							return nil, fmt.Errorf("save task: %w", err)
						}
						exec.RegisterAggregate(task) // TaskCreated → outbox
						created++
					}
				}
			}
			return created, nil
		})
		return err
	}
}

// onTaskCompleted — создаёт OperationEvent (факт) + timeline item (проекция).
func onTaskCompleted(u uow.UnitOfWork) event.Handler {
	return func(ctx context.Context, e event.DomainEvent) error {
		evt, ok := e.(*t.TaskCompleted)
		if !ok {
			return fmt.Errorf("unexpected event type: %T", e)
		}

		orgID, err := ctxkeys.OrgIDFromCtx(ctx)
		if err != nil {
			return err
		}

		_, err = u.Execute(ctx, opsProviders.NewOperationsProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
			op, ok := provider.(opsrepo.OperationsProvider)
			if !ok {
				return nil, repository.ErrInvalidProviderType
			}

			// 1. OperationEvent (журнал факта)
			taskID := evt.AggregateID()
			opType := oe.OperationType(evt.OperationType)
			opEvent := oe.New(orgID, opType, &taskID)
			opEvent.BatchID = evt.BatchID
			opEvent.ProductionUnitID = evt.ProductionUnitID
			opEvent.Payload = evt.Payload
			opEvent.Timestamp = evt.CompletedAt

			if err := op.Operations().Save(ctx, opEvent); err != nil {
				return nil, fmt.Errorf("save operation event: %w", err)
			}
			exec.RegisterAggregate(opEvent)

			// 2. Timeline item (проекция, идемпотентно через ux_timeline_items_source)
			item := &timeline.Item{
				ID:          vo.NewID(),
				Source:      timeline.TaskSource,
				ReferenceID: taskID,
				Title:       fmt.Sprintf("Task completed: %s", evt.OperationType),
				Timestamp:   evt.CompletedAt,
				Metadata:    vo.NewMetadata(),
			}
			if err := op.Timelines().Insert(ctx, item, orgID, evt.BatchID, evt.ProductionUnitID); err != nil {
				return nil, fmt.Errorf("insert timeline: %w", err)
			}

			return nil, nil
		})
		return err
	}
}

// buildTasks — 1..N задач (once / every N days / maxTimes).
func buildTasks(ownerID, batchID, unitID vo.ID, stage batch.Stage, o batch.Operation) []*t.Task {
	base := time.Now()
	if stage.OffsetDays != nil {
		base = base.AddDate(0, 0, *stage.OffsetDays)
	}

	opType := mapOperationType(o.Name) // Name → OperationType
	payload := payloadFromResources(o.Resources)

	var tasks []*t.Task
	add := func(due time.Time) {
		task := t.New(
			ownerID, o.Name, &batchID, &unitID,
			&opType, nil, &due, payload,
		)
		tasks = append(tasks, task)
	}

	if o.Recurrence == nil {
		add(base)
		return tasks
	}

	every := o.Recurrence.EveryDays
	if every <= 0 {
		every = 1
	}
	max := 30 // защита от бесконечности
	if o.Recurrence.MaxTimes != nil && *o.Recurrence.MaxTimes > 0 {
		max = *o.Recurrence.MaxTimes
	}
	for i := 0; i < max; i++ {
		add(base.AddDate(0, 0, i*every))
	}
	return tasks
}

// payloadFromResources — payload задачи из Resources (что нужно).
func payloadFromResources(resources []batch.Resource) map[string]any {
	if len(resources) == 0 {
		return nil
	}
	m := make(map[string]any, len(resources))
	for _, r := range resources {
		m[r.Name] = map[string]any{
			"type":     r.Type,
			"amount":   r.Amount,
			"unit":     r.Unit,
			"per_area": r.PerArea,
		}
	}
	return m
}

// mapOperationType — маппинг имени операции в OperationType.
// TODO: уточнить правила (пока — простой эвристический маппинг).
func mapOperationType(name string) oe.OperationType {
	switch {
	case contains(name, "полив", "water", "irrigat"):
		return oe.Irrigated
	case contains(name, "удобр", "fertiliz", "подкорм"):
		return oe.Fertilized
	case contains(name, "обработ", "spray", "опрыск"):
		return oe.Sprayed
	case contains(name, "сбор", "harvest"):
		return oe.Harvested
	case contains(name, "посев", "sow", "посад"):
		return oe.Sowed
	default:
		return oe.LayoutChanged // fallback (или добавить OTHER)
	}
}

func contains(s string, subs ...string) bool {
	for _, sub := range subs {
		if len(s) >= len(sub) && (s == sub || indexOf(s, sub) >= 0) {
			return true
		}
	}
	return false
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
