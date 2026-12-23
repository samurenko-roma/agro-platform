package operations

import (
	"context"
	"sync"

	"github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/task"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/operations/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type taskRepository struct {
	mu   sync.RWMutex
	byID map[vo.ID]*task.Task
}

func NewTaskRepository() domain.TaskRepository {
	return &taskRepository{byID: make(map[vo.ID]*task.Task)}
}

func (r *taskRepository) Save(ctx context.Context, t *task.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[t.ID] = t
	return nil
}

func (r *taskRepository) GetByID(ctx context.Context, id, ownerID vo.ID) (*task.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.byID[id]
	if !ok || t.OwnerID != ownerID {
		return nil, domain.ErrTaskNotFound // TODO: уточнить имя
	}
	return t, nil
}

func (r *taskRepository) List(ctx context.Context, filter domain.TaskFilter) ([]*task.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*task.Task, 0, len(r.byID))
	for _, t := range r.byID {
		if filter.OwnerID != (vo.ID("")) && t.OwnerID != filter.OwnerID {
			continue
		}
		if filter.BatchID != nil && (t.BatchID == nil || *t.BatchID != *filter.BatchID) {
			continue
		}
		if filter.ProductionUnitID != nil && (t.ProductionUnitID == nil || *t.ProductionUnitID != *filter.ProductionUnitID) {
			continue
		}
		if filter.Status != nil && t.Status != *filter.Status {
			continue
		}
		if filter.AssignedTo != nil {
			if t.Assignment == nil || t.Assignment.UserID != *filter.AssignedTo {
				continue
			}
		}
		if filter.DueBefore != nil && (t.DueDate == nil || t.DueDate.After(*filter.DueBefore)) {
			continue
		}
		if !filter.IncludeArchived && t.ArchivedAt != nil {
			continue
		}
		out = append(out, t)
	}
	return out, nil
}
