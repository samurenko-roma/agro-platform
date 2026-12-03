package task

import (
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"

	oe "github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/operation_event"
)

type Task struct {
	ev.BaseAggregate
	ID               vo.ID
	Title            string
	Description      *string
	OperationType    *oe.OperationType
	FarmID           vo.ID
	BatchID          *vo.ID // ← новое (было GrowingCycleID)
	ProductionUnitID *vo.ID
	PlantID          *vo.ID
	Assignment       *Assignment
	Status           Status
	Priority         Priority
	DueDate          *time.Time
	Payload          map[string]any // ← новое (план: сколько удобрения, воды)
	Actual           map[string]any // ← новое (факт: что реально сделали)
	CompletedAt      *time.Time
	Metadata         vo.Metadata
	CreatedAt        time.Time
	UpdatedAt        time.Time
	ArchivedAt       *time.Time
}

// New создаёт задачу. Если batchID/unitID/operationType заданы — они уйдут
// в TaskCreated (для аудита/UI). Склад на TaskCreated не подписан.
func New(
	farmID vo.ID,
	title string,
	batchID, unitID *vo.ID,
	operationType *oe.OperationType,
	assigneeID *vo.ID,
	dueDate *time.Time,
	payload map[string]any,
) *Task {
	now := time.Now()

	root := &Task{
		ID:               vo.NewID(),
		FarmID:           farmID,
		Title:            title,
		BatchID:          batchID,
		ProductionUnitID: unitID,
		OperationType:    operationType,
		Status:           Todo,
		Priority:         Medium,
		DueDate:          dueDate,
		Payload:          payload,
		Metadata:         vo.NewMetadata(),
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if assigneeID != nil {
		root.Assignment = &Assignment{UserID: *assigneeID}
	}

	var opTypeStr string
	if operationType != nil {
		opTypeStr = string(*operationType)
	}

	root.AddEvent(NewTaskCreated(
		root.ID,
		batchID,
		unitID,
		opTypeStr,
		assigneeID,
		dueDate,
	))

	return root
}

// Assign назначает исполнителя.
func (a *Task) Assign(userID vo.ID) error {
	if a.Status.IsTerminal() {
		return ErrAlreadyCompleted
	}
	a.Assignment = &Assignment{UserID: userID}
	a.UpdatedAt = time.Now()
	a.AddEvent(NewTaskAssigned(a.ID, userID))
	return nil
}

// Start переводит в InProgress. Недопустимый переход → ErrInvalidStatus.
func (a *Task) Start() error {
	if a.Status != Todo {
		return ErrInvalidStatus
	}
	a.Status = InProgress
	a.UpdatedAt = time.Now()
	a.AddEvent(NewTaskStarted(a.ID, a.UpdatedAt))
	return nil
}

// Complete завершает задачу. actual — факт (сколько удобрения, воды).
// Склад (inventory) и таймлайн (timeline) подписаны на TaskCompleted.
func (a *Task) Complete(actual map[string]any) error {
	if a.Status.IsTerminal() {
		return ErrAlreadyCompleted
	}
	if a.Status != InProgress {
		return ErrInvalidStatus
	}
	now := time.Now()
	a.Status = Done
	a.CompletedAt = &now
	a.UpdatedAt = now
	a.Actual = actual

	var opTypeStr string
	if a.OperationType != nil {
		opTypeStr = string(*a.OperationType)
	}

	a.AddEvent(NewTaskCompleted(
		a.ID,
		a.BatchID,
		a.ProductionUnitID,
		opTypeStr,
		actual,
		now,
	))
	return nil
}

// Cancel отменяет задачу.
func (a *Task) Cancel(reason string) error {
	if a.Status.IsTerminal() {
		return ErrAlreadyCancelled
	}
	a.Status = Cancelled
	a.UpdatedAt = time.Now()
	a.AddEvent(NewTaskCancelled(a.ID, reason))
	return nil
}
