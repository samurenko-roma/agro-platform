package cultivation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	gpq "github.com/samurenkoroma/agro-platform/internal/application/queries/cultivation/growing_plan"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/growing_plan"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/projection"
)

type growingPlanProjection struct{ db uow.DB }

func NewGrowingPlanProjection(db uow.DB) gpq.Projection {
	return &growingPlanProjection{db: db}
}

func (p *growingPlanProjection) Get(ctx context.Context, id vo.ID, ownerID vo.ID) (*gpq.Detail, error) {
	const q = `
		SELECT id, cultivated_item_id, cultivated_variant_id, name, description,
		       stages, estimated_duration_days, estimated_cost, metadata,
		       created_at, updated_at, archived_at
		FROM cultivation.growing_plans
		WHERE id = $1 AND owner_id = $2
	`
	var d gpq.Detail
	var stagesJSON, metadataJSON []byte
	err := p.db.QueryRow(ctx, q, id, ownerID).Scan(
		&d.ID, &d.CultivatedItemID, &d.CultivatedVariantID, &d.Name, &d.Description,
		&stagesJSON, &d.EstimatedDurationDays, &d.EstimatedCost, &metadataJSON,
		&d.CreatedAt, &d.UpdatedAt, &d.ArchivedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, projection.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	d.Stages = make([]gp.Stage, 0)
	if len(stagesJSON) > 0 {
		_ = json.Unmarshal(stagesJSON, &d.Stages)
	}
	if len(metadataJSON) > 0 {
		_ = json.Unmarshal(metadataJSON, &d.Metadata)
	}
	return &d, nil
}

func (p *growingPlanProjection) List(ctx context.Context, ownerID vo.ID, filter gpq.ListFilter) ([]gpq.ListItem, error) {
	q := `
		SELECT id, cultivated_item_id, cultivated_variant_id, name,
		       jsonb_array_length(stages) AS stages_count,
		       estimated_duration_days
		FROM cultivation.growing_plans
		WHERE owner_id = $1
	`
	args := []any{ownerID}
	idx := 2
	if filter.CultivatedItemID != nil {
		q += " AND cultivated_item_id = $2"
		args = append(args, *filter.CultivatedItemID)
		idx++
	}
	if filter.CultivatedVariantID != nil {
		q += fmt.Sprintf(" AND (cultivated_variant_id = $%d OR cultivated_variant_id IS NULL)", idx)
		args = append(args, *filter.CultivatedVariantID)
		idx++
		_ = idx
	}
	if filter.Archived == nil || !*filter.Archived {
		q += " AND archived_at IS NULL"
	} else {
		q += " AND archived_at IS NOT NULL"
	}
	q += " ORDER BY name"

	rows, err := p.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]gpq.ListItem, 0)
	for rows.Next() {
		var it gpq.ListItem
		if err := rows.Scan(&it.ID, &it.CultivatedItemID, &it.CultivatedVariantID,
			&it.Name, &it.StagesCount, &it.EstimatedDurationDays); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}
