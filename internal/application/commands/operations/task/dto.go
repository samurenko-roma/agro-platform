package task

import (
	"time"

	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type CreateCommand struct {
	Title            string         `json:"title" validate:"required"`
	Description      *string        `json:"description,omitempty"`
	OperationType    string         `json:"operation_type" validate:"required"`
	BatchID          *vo.ID         `json:"batch_id,omitempty"`
	ProductionUnitID *vo.ID         `json:"production_unit_id,omitempty"`
	AssigneeID       *vo.ID         `json:"assignee_id,omitempty"`
	DueDate          *time.Time     `json:"due_date,omitempty"`
	Priority         string         `json:"priority,omitempty"`
	Payload          map[string]any `json:"payload,omitempty"`
}

type CompleteCommand struct {
	ID     vo.ID          `json:"id" validate:"required"`
	Actual map[string]any `json:"actual,omitempty"`
}

type AssignCommand struct {
	ID     vo.ID `json:"id" validate:"required"`
	UserID vo.ID `json:"user_id" validate:"required"`
}
type StartCommand struct {
	ID vo.ID `json:"id" validate:"required"`
}

type CancelCommand struct {
	ID     vo.ID  `json:"id" validate:"required"`
	Reason string `json:"reason,omitempty"`
}
