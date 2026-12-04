package repository

import (
	"context"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/task"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type TaskFilter struct {
	OwnerID          vo.ID
	BatchID          *vo.ID
	ProductionUnitID *vo.ID
	Status           *task.Status
	AssignedTo       *vo.ID
	// DueBefore — «задачи на день»: due_date <= DueBefore (обычно конец дня)
	DueBefore *time.Time
	// IncludeArchived — по умолчанию false
	IncludeArchived bool
}

type TaskRepository interface {
	Save(ctx context.Context, t *task.Task) error
	GetByID(ctx context.Context, id, ownerID vo.ID) (*task.Task, error)
	List(ctx context.Context, filter TaskFilter) ([]*task.Task, error)
}
