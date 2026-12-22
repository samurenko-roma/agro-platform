package operations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	oe "github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/operation_event"
	"github.com/samurenkoroma/agro-platform/internal/domain/operations/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type operationRepository struct{ db uow.DB }

func NewOperationRepository(db uow.DB) repository.OperationRepository {
	return &operationRepository{db: db}
}

func (r *operationRepository) Save(ctx context.Context, e *oe.OperationEvent) error {
	payloadJSON, err := json.Marshal(e.Payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	metadataJSON, err := json.Marshal(e.Metadata)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}

	const q = `
		INSERT INTO operations.operation_events (
			id, owner_id, task_id, batch_id, production_unit_id, harvest_batch_id, yield_batch_id,
			operation_type, performed_by, occurred_at,
			payload, metadata, created_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8,
			$9, $10, $11,
			$12, $13
		)
		ON CONFLICT (id) DO NOTHING
	`
	_, err = r.db.Exec(ctx, q,
		e.ID, e.OwnerID, e.TaskID, e.BatchID, e.ProductionUnitID,
		e.HarvestBatchID, e.YieldBatchID,
		e.Type, e.PerformedBy, e.Timestamp,
		payloadJSON, metadataJSON, time.Now(),
	)
	return err
}

func (r *operationRepository) GetByID(ctx context.Context, id, ownerID vo.ID) (*oe.OperationEvent, error) {
	const q = `
		SELECT id, owner_id, task_id, batch_id, production_unit_id,
		        harvest_batch_id, yield_batch_id,
		       operation_type, performed_by, occurred_at,
		       payload, metadata
		FROM operations.operation_events
		WHERE id = $1 AND owner_id = $2
	`
	ev, err := scanOperation(r.db.QueryRow(ctx, q, id, ownerID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return ev, err
}

func (r *operationRepository) List(ctx context.Context, filter repository.OperationFilter) ([]*oe.OperationEvent, error) {
	q := `
		SELECT id, owner_id, task_id, batch_id, production_unit_id,
		        harvest_batch_id, yield_batch_id,
		       operation_type, performed_by, occurred_at,
		       payload, metadata
		FROM operations.operation_events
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
	if filter.Type != nil {
		args = append(args, *filter.Type)
		q += fmt.Sprintf(" AND operation_type = $%d", len(args))
	}
	if filter.From != nil {
		args = append(args, *filter.From)
		q += fmt.Sprintf(" AND occurred_at >= $%d", len(args))
	}
	if filter.To != nil {
		args = append(args, *filter.To)
		q += fmt.Sprintf(" AND occurred_at <= $%d", len(args))
	}
	q += " ORDER BY occurred_at DESC"

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*oe.OperationEvent, 0)
	for rows.Next() {
		ev, err := scanOperation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

func scanOperation(row interface{ Scan(...any) error }) (*oe.OperationEvent, error) {
	var (
		ev           oe.OperationEvent
		payloadJSON  []byte
		metadataJSON []byte
	)
	if err := row.Scan(
		&ev.ID, &ev.OwnerID, &ev.TaskID, &ev.BatchID, &ev.ProductionUnitID,
		&ev.HarvestBatchID, &ev.YieldBatchID,
		&ev.Type, &ev.PerformedBy, &ev.Timestamp,
		&payloadJSON, &metadataJSON,
	); err != nil {
		return nil, err
	}
	if len(payloadJSON) > 0 {
		if err := json.Unmarshal(payloadJSON, &ev.Payload); err != nil {
			return nil, err
		}
	}
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &ev.Metadata); err != nil {
			return nil, err
		}
	}
	return &ev, nil
}
