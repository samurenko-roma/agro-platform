package task

import (
	"context"
	"time"

	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type ListItem struct {
	ID               vo.ID      `json:"id"`
	Title            string     `json:"title"`
	Description      *string    `json:"description,omitempty"`
	OperationType    string     `json:"operationType"`
	Status           string     `json:"status"`
	Priority         string     `json:"priority"`
	BatchID          *vo.ID     `json:"batchId,omitempty"`
	ProductionUnitID *vo.ID     `json:"productionUnitId,omitempty"`
	AssigneeID       *vo.ID     `json:"assigneeId,omitempty"`
	DueDate          *time.Time `json:"dueDate,omitempty"`
	StartedAt        *time.Time `json:"startedAt,omitempty"`
	CompletedAt      *time.Time `json:"completedAt,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}

type ListFilter struct {
	BatchID          *vo.ID
	ProductionUnitID *vo.ID
	Status           *string
	AssignedTo       *vo.ID
	DueBefore        *time.Time
	IncludeArchived  bool
}

type Projection interface {
	List(ctx context.Context, ownerID vo.ID, filter ListFilter) ([]ListItem, error)
}
