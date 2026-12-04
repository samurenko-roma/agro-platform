package task

import (
	"context"
	"fmt"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	oe "github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/operation_event"
	t "github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/task"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/operations/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type Handler struct {
	uow uow.UnitOfWork
}

func NewHandler(uow uow.UnitOfWork) *Handler {
	return &Handler{uow: uow}
}

// Create
// @Summary Создать задачу
// @Tags operations
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateCommand true "Задача"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Router /api/commands/operations.task.create [post]
func (h *Handler) Create(ctx context.Context, cmd any) (any, error) {
	c, ok := cmd.(*CreateCommand)
	if !ok {
		return nil, commands.ErrInvalidCommandType
	}

	ownerID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	opType := oe.OperationType(c.OperationType)
	if !isValidOperationType(opType) {
		return nil, fmt.Errorf("invalid operation_type: %s", c.OperationType)
	}

	return h.uow.Execute(ctx, providers.NewOperationsProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		op, ok := provider.(domain.OperationsProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}

		task := t.New(
			ownerID,
			c.Title,
			c.BatchID,
			c.ProductionUnitID,
			&opType,
			c.AssigneeID,
			c.DueDate,
			c.Payload,
		)
		if c.Description != nil {
			task.Description = c.Description
		}
		if c.Priority != "" {
			p := t.Priority(c.Priority)
			if !p.IsValid() {
				return nil, fmt.Errorf("invalid priority: %s", c.Priority)
			}
			task.Priority = p
		}

		if err := op.Tasks().Save(ctx, task); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(task)

		return response.IdResponse{ID: task.ID}, nil
	})
}

// Complete
// @Summary Завершить задачу
// @Tags operations
// @Security BearerAuth
// @Param request body CompleteCommand true "Завершение"
// @Success 200
// @Router /api/commands/operations.task.complete [post]
func (h *Handler) Complete(ctx context.Context, cmd any) (any, error) {
	c, ok := cmd.(*CompleteCommand)
	if !ok {
		return nil, commands.ErrInvalidCommandType
	}

	ownerID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	userID, _ := ctxkeys.UserIDFromCtx(ctx) // может быть пустым (системная задача)

	return h.uow.Execute(ctx, providers.NewOperationsProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		op, ok := provider.(domain.OperationsProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}

		task, err := op.Tasks().GetByID(ctx, c.ID, ownerID)
		if err != nil {
			return nil, err
		}

		if task == nil {
			return nil, fmt.Errorf("task %s not found", c.ID)
		}
		if err := EnsureOwnership(ctx, task); err != nil { // ← новое
			return nil, err
		}

		if err := task.Complete(c.Actual); err != nil {
			return nil, err
		}

		if err := op.Tasks().Save(ctx, task); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(task)

		var performedBy *vo.ID
		if !userID.IsZero() {
			performedBy = &userID
		}
		opEvent := oe.New(ownerID, *task.OperationType, &task.ID)
		opEvent.BatchID = task.BatchID
		opEvent.ProductionUnitID = task.ProductionUnitID
		opEvent.PerformedBy = performedBy
		opEvent.Payload = c.Actual
		opEvent.Timestamp = time.Now()

		if err := op.Operations().Save(ctx, opEvent); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(opEvent)

		return nil, nil
	})
}

// Start
// @Summary Назначить исполнителя
// @Tags operations
// @Security BearerAuth
// @Param request body StartCommand true "Назначение"
// @Success 200
// @Router /api/commands/operations.task.start [post]
func (h *Handler) Start(ctx context.Context, cmd any) (any, error) {
	c, ok := cmd.(*StartCommand)
	if !ok {
		return nil, commands.ErrInvalidCommandType
	}
	ownerID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	return h.uow.Execute(ctx, providers.NewOperationsProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		op, ok := provider.(domain.OperationsProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}

		task, err := op.Tasks().GetByID(ctx, c.ID, ownerID)
		if err != nil {
			return nil, err
		}
		if task == nil {
			return nil, fmt.Errorf("task %s not found", c.ID)
		}
		if err := EnsureOwnership(ctx, task); err != nil { // ← новое
			return nil, err
		}
		if err := task.Start(); err != nil {
			return nil, err
		}
		if err := op.Tasks().Save(ctx, task); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(task)
		return nil, nil
	})
}

// Assign
// @Summary Назначить исполнителя
// @Tags operations
// @Security BearerAuth
// @Param request body AssignCommand true "Назначение"
// @Success 200
// @Router /api/commands/operations.task.assign [post]
func (h *Handler) Assign(ctx context.Context, cmd any) (any, error) {
	c, ok := cmd.(*AssignCommand)
	if !ok {
		return nil, commands.ErrInvalidCommandType
	}

	ownerID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	return h.uow.Execute(ctx, providers.NewOperationsProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		op, ok := provider.(domain.OperationsProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}

		task, err := op.Tasks().GetByID(ctx, c.ID, ownerID)
		if err != nil {
			return nil, err
		}
		if task == nil {
			return nil, fmt.Errorf("task %s not found", c.ID)
		}

		if err := task.Assign(c.UserID); err != nil {
			return nil, err
		}
		if err := op.Tasks().Save(ctx, task); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(task)
		return nil, nil
	})
}

// Cancel
// @Summary Назначить исполнителя
// @Tags operations
// @Security BearerAuth
// @Param request body CancelCommand true "Назначение"
// @Success 200
// @Router /api/commands/operations.task.assign [post]
func (h *Handler) Cancel(ctx context.Context, cmd any) (any, error) {
	c, ok := cmd.(*CancelCommand)
	if !ok {
		return nil, commands.ErrInvalidCommandType
	}

	ownerID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	return h.uow.Execute(ctx, providers.NewOperationsProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		op, ok := provider.(domain.OperationsProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}

		task, err := op.Tasks().GetByID(ctx, c.ID, ownerID)
		if err != nil {
			return nil, err
		}
		if task == nil {
			return nil, fmt.Errorf("task %s not found", c.ID)
		}
		if err := EnsureOwnership(ctx, task); err != nil { // ← новое
			return nil, err
		}
		if err := task.Cancel(c.Reason); err != nil {
			return nil, err
		}
		if err := op.Tasks().Save(ctx, task); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(task)
		return nil, nil
	})
}

func isValidOperationType(t oe.OperationType) bool {
	switch t {
	case oe.Plowed, oe.Sowed, oe.Transplanted, oe.Irrigated,
		oe.Fertilized, oe.Sprayed, oe.Harvested, oe.PlantDiscarded,
		oe.PHAdjusted, oe.ECAdjusted, oe.ReservoirRefilled,
		oe.LightChanged, oe.SensorAlert, oe.LayoutChanged:
		return true
	}
	return false
}
