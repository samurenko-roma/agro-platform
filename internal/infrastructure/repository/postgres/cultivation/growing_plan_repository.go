package cultivation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/growing_plan"
	"github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type growingPlanRepository struct {
	db uow.DB
}

func NewGrowingPlanRepository(db uow.DB) repository.GrowingPlanRepository {
	return &growingPlanRepository{db: db}
}

func (r *growingPlanRepository) Save(ctx context.Context, plan *gp.GrowingPlan) error {
	stagesJSON, err := json.Marshal(plan.Stages)
	if err != nil {
		return fmt.Errorf("marshal stages: %w", err)
	}
	metadataJSON, err := json.Marshal(plan.Metadata)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}

	const q = `
		INSERT INTO cultivation.growing_plans (
			id, owner_id, cultivated_item_id, cultivated_variant_id,
			name, description, stages, estimated_duration_days, estimated_cost,
			metadata, created_at, updated_at, archived_at
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7, $8, $9,
			$10, $11, $12, $13
		)
		ON CONFLICT (id) DO UPDATE SET
			cultivated_item_id      = EXCLUDED.cultivated_item_id,
			cultivated_variant_id   = EXCLUDED.cultivated_variant_id,
			name                    = EXCLUDED.name,
			description             = EXCLUDED.description,
			stages                  = EXCLUDED.stages,
			estimated_duration_days = EXCLUDED.estimated_duration_days,
			estimated_cost          = EXCLUDED.estimated_cost,
			metadata                = EXCLUDED.metadata,
			archived_at             = EXCLUDED.archived_at,
			updated_at              = now()
	`

	_, err = r.db.Exec(ctx, q,
		plan.ID,
		plan.OwnerID,
		plan.CultivatedItemID,
		plan.CultivatedVariantID,
		plan.Name,
		plan.Description,
		stagesJSON,
		plan.EstimatedDurationDays,
		plan.EstimatedCost,
		metadataJSON,
		plan.CreatedAt,
		plan.UpdatedAt,
		plan.ArchivedAt,
	)
	return err
}

func (r *growingPlanRepository) GetByID(ctx context.Context, id vo.ID, ownerID vo.ID) (*gp.GrowingPlan, error) {
	const q = `
		SELECT id, owner_id, cultivated_item_id, cultivated_variant_id,
		       name, description, stages, estimated_duration_days, estimated_cost,
		       metadata, created_at, updated_at, archived_at
		FROM cultivation.growing_plans
		WHERE id = $1 AND owner_id = $2
	`
	row := r.db.QueryRow(ctx, q, id, ownerID)
	plan, err := scanPlan(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return plan, err
}

func (r *growingPlanRepository) List(ctx context.Context, filter repository.GrowingPlanFilter) ([]*gp.GrowingPlan, error) {
	q := `
		SELECT id, owner_id, cultivated_item_id, cultivated_variant_id,
		       name, description, stages, estimated_duration_days, estimated_cost,
		       metadata, created_at, updated_at, archived_at
		FROM cultivation.growing_plans
		WHERE owner_id = $1
	`
	args := []any{filter.OwnerID}
	argIdx := 2

	if filter.CultivatedItemID != nil {
		q += fmt.Sprintf(" AND cultivated_item_id = $%d", argIdx)
		args = append(args, *filter.CultivatedItemID)
		argIdx++
	}
	if filter.CultivatedVariantID != nil {
		q += fmt.Sprintf(" AND cultivated_variant_id = $%d", argIdx)
		args = append(args, *filter.CultivatedVariantID)
		argIdx++
		_ = argIdx
	}
	if filter.Archived == nil || !*filter.Archived {
		q += " AND archived_at IS NULL"
	} else {
		q += " AND archived_at IS NOT NULL"
	}
	q += " ORDER BY name"

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]*gp.GrowingPlan, 0)
	for rows.Next() {
		plan, err := scanPlan(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, plan)
	}
	return result, rows.Err()
}

func (r *growingPlanRepository) Archive(ctx context.Context, id vo.ID) error {
	const q = `
		UPDATE cultivation.growing_plans
		SET archived_at = now(), updated_at = now()
		WHERE id = $1 AND archived_at IS NULL
	`
	tag, err := r.db.Exec(ctx, q, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

// ---------- helpers ----------

func scanPlan(row interface{ Scan(...any) error }) (*gp.GrowingPlan, error) {
	var (
		plan         gp.GrowingPlan
		stagesJSON   []byte
		metadataJSON []byte
	)
	if err := row.Scan(
		&plan.ID, &plan.OwnerID, &plan.CultivatedItemID, &plan.CultivatedVariantID,
		&plan.Name, &plan.Description, &stagesJSON, &plan.EstimatedDurationDays, &plan.EstimatedCost,
		&metadataJSON, &plan.CreatedAt, &plan.UpdatedAt, &plan.ArchivedAt,
	); err != nil {
		return nil, err
	}
	plan.Stages = make([]gp.Stage, 0)
	if len(stagesJSON) > 0 {
		if err := json.Unmarshal(stagesJSON, &plan.Stages); err != nil {
			return nil, err
		}
	}
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &plan.Metadata); err != nil {
			return nil, err
		}
	}
	return &plan, nil
}
