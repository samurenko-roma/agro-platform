package operations

import (
	"context"
	"fmt"

	taskQ "github.com/samurenkoroma/agro-platform/internal/application/queries/operations/task"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type taskProjection struct{ db uow.DB }

func NewTaskProjection(db uow.DB) taskQ.Projection {
	return &taskProjection{db: db}
}

func (p *taskProjection) List(ctx context.Context, ownerID vo.ID, filter taskQ.ListFilter) ([]taskQ.ListItem, error) {
	q := `
		SELECT id, title, description, operation_type, status, priority,
		       batch_id, production_unit_id, assignee_id,
		       due_date, started_at, completed_at,
		       created_at, updated_at
		FROM operations.tasks
		WHERE owner_id = $1
	`
	args := []any{ownerID}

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

	rows, err := p.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]taskQ.ListItem, 0)
	for rows.Next() {
		var it taskQ.ListItem
		if err := rows.Scan(
			&it.ID, &it.Title, &it.Description, &it.OperationType, &it.Status, &it.Priority,
			&it.BatchID, &it.ProductionUnitID, &it.AssigneeID,
			&it.DueDate, &it.StartedAt, &it.CompletedAt,
			&it.CreatedAt, &it.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}
