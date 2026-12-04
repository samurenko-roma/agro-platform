package operations

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/timeline"
	"github.com/samurenkoroma/agro-platform/internal/domain/operations/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type timelineRepository struct{ db uow.DB }

func NewTimelineRepository(db uow.DB) repository.TimelineRepository {
	return &timelineRepository{db: db}
}

func (r *timelineRepository) Insert(ctx context.Context, item *timeline.Item, ownerID vo.ID, batchID, unitID *vo.ID) error {
	payloadJSON, err := json.Marshal(item.Metadata)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}

	const q = `
		INSERT INTO operations.timeline_items (
			id, owner_id, batch_id, production_unit_id,
			source_type, source_id,
			title, description, payload,
			occurred_at, created_at
		) VALUES (
			$1, $2, $3, $4,
			$5, $6,
			$7, $8, $9,
			$10, $11
		)
		ON CONFLICT (source_type, source_id) DO NOTHING
	`
	_, err = r.db.Exec(ctx, q,
		item.ID, ownerID, batchID, unitID,
		item.Source, item.ReferenceID,
		item.Title, item.Description, payloadJSON,
		item.Timestamp, time.Now(),
	)
	return err
}

func (r *timelineRepository) List(ctx context.Context, filter repository.TimelineFilter) ([]*timeline.Item, error) {
	q := `
		SELECT id, source_type, source_id,title, description, payload, occurred_at
		FROM operations.timeline_items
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
	if filter.Before != nil {
		args = append(args, *filter.Before)
		q += fmt.Sprintf(" AND occurred_at < $%d", len(args))
	}
	q += " ORDER BY occurred_at DESC"
	if filter.Limit > 0 {
		args = append(args, filter.Limit)
		q += fmt.Sprintf(" LIMIT $%d", len(args))
	} else {
		q += " LIMIT 100"
	}

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*timeline.Item, 0)
	for rows.Next() {
		var (
			item         timeline.Item
			metadataJSON []byte
		)
		if err := rows.Scan(
			&item.ID, &item.Source, &item.ReferenceID,
			&item.Title, &item.Description, &metadataJSON,
			&item.Timestamp,
		); err != nil {
			return nil, err
		}
		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &item.Metadata); err != nil {
				return nil, err
			}
		}
		out = append(out, &item)
	}
	return out, rows.Err()
}
