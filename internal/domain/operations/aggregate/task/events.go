package task

import (
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

const (
	EventTaskCreated   = "operations.task.created"
	EventTaskAssigned  = "operations.task.assigned"
	EventTaskStarted   = "operations.task.started"
	EventTaskCompleted = "operations.task.completed"
	EventTaskCancelled = "operations.task.cancelled"
)

func init() {
	ev.Register(EventTaskCreated, func() ev.DomainEvent { return &TaskCreated{} })
	ev.Register(EventTaskAssigned, func() ev.DomainEvent { return &TaskAssigned{} })
	ev.Register(EventTaskStarted, func() ev.DomainEvent { return &TaskStarted{} })
	ev.Register(EventTaskCompleted, func() ev.DomainEvent { return &TaskCompleted{} })
	ev.Register(EventTaskCancelled, func() ev.DomainEvent { return &TaskCancelled{} })
}

// TaskCreated — для аудита/UI. Не для склада (склад — на TaskCompleted).
type TaskCreated struct {
	ev.BaseEvent
	BatchID          *vo.ID
	ProductionUnitID *vo.ID
	OperationType    string
	AssigneeID       *vo.ID
	DueDate          *time.Time
}

func NewTaskCreated(
	id vo.ID,
	batchID, unitID *vo.ID,
	operationType string,
	assigneeID *vo.ID,
	dueDate *time.Time,
) *TaskCreated {
	return &TaskCreated{
		BaseEvent:        ev.NewBaseEvent(id, EventTaskCreated),
		BatchID:          batchID,
		ProductionUnitID: unitID,
		OperationType:    operationType,
		AssigneeID:       assigneeID,
		DueDate:          dueDate,
	}
}

type TaskAssigned struct {
	ev.BaseEvent
	UserID vo.ID
}

func NewTaskAssigned(id, userID vo.ID) *TaskAssigned {
	return &TaskAssigned{BaseEvent: ev.NewBaseEvent(id, EventTaskAssigned), UserID: userID}
}

type TaskStarted struct {
	ev.BaseEvent
	StartedAt time.Time
}

func NewTaskStarted(id vo.ID, at time.Time) *TaskStarted {
	return &TaskStarted{BaseEvent: ev.NewBaseEvent(id, EventTaskStarted), StartedAt: at}
}

// TaskCompleted — ГЛАВНОЕ событие для склада (списание) и таймлайна.
type TaskCompleted struct {
	ev.BaseEvent
	BatchID          *vo.ID
	OwnerId          vo.ID
	ProductionUnitID *vo.ID
	OperationType    string
	Payload          map[string]any // факт: сколько удобрения, воды и т.д.
	CompletedAt      time.Time
}

func NewTaskCompleted(
	id vo.ID,
	batchID, unitID *vo.ID,
	ownerId vo.ID,
	operationType string,
	payload map[string]any,
	at time.Time,
) *TaskCompleted {
	return &TaskCompleted{
		BaseEvent:        ev.NewBaseEvent(id, EventTaskCompleted),
		BatchID:          batchID,
		ProductionUnitID: unitID,
		OwnerId:          ownerId,
		OperationType:    operationType,
		Payload:          payload,
		CompletedAt:      at,
	}
}

type TaskCancelled struct {
	ev.BaseEvent
	Reason string
}

func NewTaskCancelled(id vo.ID, reason string) *TaskCancelled {
	return &TaskCancelled{BaseEvent: ev.NewBaseEvent(id, EventTaskCancelled), Reason: reason}
}
