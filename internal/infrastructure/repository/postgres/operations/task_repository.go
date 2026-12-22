package operations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	operationevent "github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/operation_event"
	t "github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/task"
	"github.com/samurenkoroma/agro-platform/internal/domain/operations/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	base "github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type taskRepository struct{ db uow.DB }

func NewTaskRepository(db uow.DB) repository.TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Save(ctx context.Context, task *t.Task) error {
	payloadJSON, err := json.Marshal(task.Payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	actualJSON, err := json.Marshal(task.Actual)
	if err != nil {
		return fmt.Errorf("marshal actual: %w", err)
	}
	metadataJSON, err := json.Marshal(task.Metadata)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}

	var assigneeID *vo.ID
	if task.Assignment != nil {
		assigneeID = &task.Assignment.UserID
	}

	var operationType *string
	if task.OperationType != nil {
		s := string(*task.OperationType)
		operationType = &s
	}

	const q = `
		INSERT INTO operations.tasks (
			id, owner_id, batch_id, production_unit_id,
			title, description, operation_type,
			status, priority, assignee_id,
			due_date, started_at, completed_at,
			payload, actual, metadata,
			created_at, updated_at, archived_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8,
			$9, $10, $11,
			$12, $13, $14,
			$15, $16, $17,
			$18, $19
		)
		ON CONFLICT (id) DO UPDATE SET
			batch_id           = EXCLUDED.batch_id,
			production_unit_id = EXCLUDED.production_unit_id,
			title              = EXCLUDED.title,
			description        = EXCLUDED.description,
			operation_type     = EXCLUDED.operation_type,
			status             = EXCLUDED.status,
			priority           = EXCLUDED.priority,
			assignee_id        = EXCLUDED.assignee_id,
			due_date           = EXCLUDED.due_date,
			started_at         = EXCLUDED.started_at,
			completed_at       = EXCLUDED.completed_at,
			payload            = EXCLUDED.payload,
			actual             = EXCLUDED.actual,
			metadata           = EXCLUDED.metadata,
			archived_at        = EXCLUDED.archived_at,
			updated_at         = now()
		WHERE operations.tasks.owner_id = EXCLUDED.owner_id
	`

	tag, err := r.db.Exec(ctx, q,
		task.ID, task.OwnerID, task.BatchID, task.ProductionUnitID,
		task.Title, task.Description, operationType,
		task.Status, task.Priority, assigneeID,
		task.DueDate, task.StartedAt, task.CompletedAt,
		payloadJSON, actualJSON, metadataJSON,
		task.CreatedAt, task.UpdatedAt, task.ArchivedAt,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return base.ErrOwnerMismatch
	}
	return nil
}

func (r *taskRepository) GetByID(ctx context.Context, id, ownerID vo.ID) (*t.Task, error) {
	const q = `
		SELECT id, owner_id, batch_id, production_unit_id,
		       title, description, operation_type,
		       status, priority, assignee_id,
		       due_date, started_at, completed_at,
		       payload, actual, metadata,
		       created_at, updated_at, archived_at
		FROM operations.tasks
		WHERE id = $1 AND owner_id = $2
	`
	task, err := scanTask(r.db.QueryRow(ctx, q, id, ownerID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return task, err
}

func (r *taskRepository) List(ctx context.Context, filter repository.TaskFilter) ([]*t.Task, error) {
	q := `
		SELECT id, owner_id, batch_id, production_unit_id,
		       title, description, operation_type,
		       status, priority, assignee_id,
		       due_date, started_at, completed_at,
		       payload, actual, metadata,
		       created_at, updated_at, archived_at
		FROM operations.tasks
		WHERE owner_id = $1
	`
	args := []any{filter.OwnerID}

	if filter.BatchID != nil {
		args = append(args, *filter.BatchID)
		q += fmt.Sprintf(" AND batch_id = $%d", len(args))
	}
	if filter.ProductionUnitID != nil {
		args = append(args, *filter.ProductionUnitID)
		q += fmt.Sprintf(" AND production_unit_id = $%d", len(args))
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		q += fmt.Sprintf(" AND status = $%d", len(args))
	}
	if filter.AssignedTo != nil {
		args = append(args, *filter.AssignedTo)
		q += fmt.Sprintf(" AND assignee_id = $%d", len(args))
	}
	if filter.DueBefore != nil {
		args = append(args, *filter.DueBefore)
		q += fmt.Sprintf(" AND due_date <= $%d", len(args))
	}
	if !filter.IncludeArchived {
		q += " AND archived_at IS NULL"
	}
	q += " ORDER BY COALESCE(due_date, created_at) ASC"

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*t.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, task)
	}
	return out, rows.Err()
}

// ---- scan ----

func scanTask(row interface{ Scan(...any) error }) (*t.Task, error) {
	var (
		task          t.Task
		description   *string
		operationType *string
		assigneeID    *vo.ID
		payloadJSON   []byte
		actualJSON    []byte
		metadataJSON  []byte
	)

	if err := row.Scan(
		&task.ID, &task.OwnerID, &task.BatchID, &task.ProductionUnitID,
		&task.Title, &description, &operationType,
		&task.Status, &task.Priority, &assigneeID,
		&task.DueDate, &task.StartedAt, &task.CompletedAt,
		&payloadJSON, &actualJSON, &metadataJSON,
		&task.CreatedAt, &task.UpdatedAt, &task.ArchivedAt,
	); err != nil {
		return nil, err
	}

	task.Description = description
	if operationType != nil {
		ot := operationevent.OperationType(*operationType)
		task.OperationType = &ot
	}
	if assigneeID != nil {
		task.Assignment = &t.Assignment{UserID: *assigneeID}
	}
	if len(payloadJSON) > 0 {
		if err := json.Unmarshal(payloadJSON, &task.Payload); err != nil {
			return nil, fmt.Errorf("unmarshal payload: %w", err)
		}
	}
	if len(actualJSON) > 0 {
		if err := json.Unmarshal(actualJSON, &task.Actual); err != nil {
			return nil, fmt.Errorf("unmarshal actual: %w", err)
		}
	}
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &task.Metadata); err != nil {
			return nil, fmt.Errorf("unmarshal metadata: %w", err)
		}
	}
	return &task, nil
}
