package cultivation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	pl "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	"github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	base "github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type batchRepository struct {
	db uow.DB
}

func NewBatchRepository(db uow.DB) repository.BatchRepository {
	return &batchRepository{db: db}
}

func (r *batchRepository) Save(ctx context.Context, p *pl.Batch) error {
	stagesJSON, err := json.Marshal(p.Stages)
	if err != nil {
		return fmt.Errorf("marshal stages: %w", err)
	}
	metadataJSON, err := json.Marshal(p.Metadata)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}
	var spacingJSON []byte
	if p.Spacing != nil {
		spacingJSON, err = json.Marshal(p.Spacing)
		if err != nil {
			return fmt.Errorf("marshal spacing: %w", err)
		}
	}

	const q = `
		INSERT INTO cultivation.batches (
			id, owner_id, production_unit_id, cultivated_item_id, cultivated_variant_id,
			plan_id, status, started_at, expected_harvest_at, actual_harvest_at, completed_at,
			seeds_count, seeds_weight_g, count, area_m2, spacing, stages,
			water_liters, fertilizer_kg, total_cost, harvested_weight_kg, harvested_count,
			notes, metadata, created_at, updated_at, archived_at, accumulated_gdd, last_gdd_calc_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10, $11,
			$12, $13, $14, $15, $16, $17,
			$18, $19, $20, $21, $22,
			$23, $24, $25, $26, $27, $28, $29
		)
		ON CONFLICT (id) DO UPDATE SET
			cultivated_item_id    = EXCLUDED.cultivated_item_id,
			cultivated_variant_id = EXCLUDED.cultivated_variant_id,
			plan_id               = EXCLUDED.plan_id,
			status                = EXCLUDED.status,
			started_at            = EXCLUDED.started_at,
			expected_harvest_at   = EXCLUDED.expected_harvest_at,
			actual_harvest_at     = EXCLUDED.actual_harvest_at,
			completed_at          = EXCLUDED.completed_at,
			seeds_count           = EXCLUDED.seeds_count,
			seeds_weight_g        = EXCLUDED.seeds_weight_g,
			count                 = EXCLUDED.count,
			area_m2               = EXCLUDED.area_m2,
			spacing               = EXCLUDED.spacing,
			stages                = EXCLUDED.stages,
			water_liters          = EXCLUDED.water_liters,
			fertilizer_kg         = EXCLUDED.fertilizer_kg,
			total_cost            = EXCLUDED.total_cost,
			harvested_weight_kg   = EXCLUDED.harvested_weight_kg,
			harvested_count       = EXCLUDED.harvested_count,
			notes                 = EXCLUDED.notes,
			metadata              = EXCLUDED.metadata,
			archived_at           = EXCLUDED.archived_at,
			updated_at            = now(),
			accumulated_gdd = EXCLUDED.accumulated_gdd,
			last_gdd_calc_at = EXCLUDED.last_gdd_calc_at
		WHERE cultivation.batches.owner_id = EXCLUDED.owner_id
	`

	tag, err := r.db.Exec(ctx, q,
		p.ID, p.OwnerID, p.ProductionUnitID, p.CultivatedItemID, p.CultivatedVariantID,
		p.PlanID, p.Status, p.StartedAt, p.ExpectedHarvestAt, p.ActualHarvestAt, p.CompletedAt,
		p.SeedsCount, p.SeedsWeightG, p.Count, p.AreaM2, spacingJSON, stagesJSON,
		p.WaterLiters, p.FertilizerKG, p.TotalCost, p.HarvestedWeightKG, p.HarvestedCount,
		p.Notes, metadataJSON, p.CreatedAt, p.UpdatedAt, p.ArchivedAt, p.AccumulatedGDD, p.LastGDDCalcAt,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return base.ErrOwnerMismatch
	}
	return nil
}

func (r *batchRepository) GetByID(ctx context.Context, id vo.ID, ownerID vo.ID) (*pl.Batch, error) {
	const q = `
		SELECT id, owner_id, production_unit_id, cultivated_item_id, cultivated_variant_id,
		       plan_id, status, started_at, expected_harvest_at, actual_harvest_at, completed_at,
		       seeds_count, seeds_weight_g, count, area_m2, spacing, stages,
		       water_liters, fertilizer_kg, total_cost, harvested_weight_kg, harvested_count,
		       notes, metadata, created_at, updated_at, archived_at, accumulated_gdd, last_gdd_calc_at
		FROM cultivation.batches
		WHERE id = $1 AND owner_id = $2
	`
	p, err := scanBatch(r.db.QueryRow(ctx, q, id, ownerID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

func (r *batchRepository) List(ctx context.Context, filter repository.BatchFilter) ([]*pl.Batch, error) {
	q := `
		SELECT id, owner_id, production_unit_id, cultivated_item_id, cultivated_variant_id,
		       plan_id, status, started_at, expected_harvest_at, actual_harvest_at, completed_at,
		       seeds_count, seeds_weight_g, count, area_m2, spacing, stages,
		       water_liters, fertilizer_kg, total_cost, harvested_weight_kg, harvested_count,
		       notes, metadata, created_at, updated_at, archived_at, accumulated_gdd, last_gdd_calc_at
		FROM cultivation.batches
		WHERE 1=1
	`
	args := []any{}
	idx := 1
	if filter.OwnerID != nil {
		q += fmt.Sprintf(" AND owner_id = $%d", idx)
		args = append(args, *filter.OwnerID)
		idx++
	}
	if filter.ProductionUnitID != nil {
		q += fmt.Sprintf(" AND production_unit_id = $%d", idx)
		args = append(args, *filter.ProductionUnitID)
		idx++
	}
	if filter.CultivatedItemID != nil {
		q += fmt.Sprintf(" AND cultivated_item_id = $%d", idx)
		args = append(args, *filter.CultivatedItemID)
		idx++
	}
	if len(filter.Statuses) > 0 {
		statuses := make([]string, len(filter.Statuses))
		for i, s := range filter.Statuses {
			statuses[i] = string(s)
		}
		q += fmt.Sprintf(" AND status = ANY($%d::text[])", idx)
		args = append(args, statuses)
		idx++
		_ = idx
	}
	if filter.Archived == nil || !*filter.Archived {
		q += " AND archived_at IS NULL"
	} else {
		q += " AND archived_at IS NOT NULL"
	}
	q += " ORDER BY COALESCE(started_at, created_at) DESC"

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*pl.Batch, 0)
	for rows.Next() {
		p, err := scanBatch(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *batchRepository) Archive(ctx context.Context, id vo.ID) error {
	const q = `
		UPDATE cultivation.batches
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

func scanBatch(row interface{ Scan(...any) error }) (*pl.Batch, error) {
	var (
		p            pl.Batch
		spacingJSON  []byte
		stagesJSON   []byte
		metadataJSON []byte
	)
	if err := row.Scan(
		&p.ID, &p.OwnerID, &p.ProductionUnitID, &p.CultivatedItemID, &p.CultivatedVariantID,
		&p.PlanID, &p.Status, &p.StartedAt, &p.ExpectedHarvestAt, &p.ActualHarvestAt, &p.CompletedAt,
		&p.SeedsCount, &p.SeedsWeightG, &p.Count, &p.AreaM2, &spacingJSON, &stagesJSON,
		&p.WaterLiters, &p.FertilizerKG, &p.TotalCost, &p.HarvestedWeightKG, &p.HarvestedCount,
		&p.Notes, &metadataJSON, &p.CreatedAt, &p.UpdatedAt, &p.ArchivedAt, &p.AccumulatedGDD, &p.LastGDDCalcAt,
	); err != nil {
		return nil, err
	}
	if len(spacingJSON) > 0 {
		var s pl.Spacing
		if err := json.Unmarshal(spacingJSON, &s); err != nil {
			return nil, err
		}
		p.Spacing = &s
	}
	p.Stages = make([]pl.Stage, 0)
	if len(stagesJSON) > 0 {
		if err := json.Unmarshal(stagesJSON, &p.Stages); err != nil {
			return nil, err
		}
	}
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &p.Metadata); err != nil {
			return nil, err
		}
	}
	return &p, nil
}

func (r *batchRepository) AcquireAdvisoryXactLock(ctx context.Context, key int64) (bool, error) {
	const q = `SELECT pg_try_advisory_xact_lock($1::bigint)`
	var acquired bool
	if err := r.db.QueryRow(ctx, q, key).Scan(&acquired); err != nil {
		return false, err
	}
	return acquired, nil
}

func (r *batchRepository) ReleaseAdvisoryLock(ctx context.Context, key int64) error {
	const q = `SELECT pg_advisory_unlock($1)`
	_, err := r.db.Exec(ctx, q, key)
	return err
}
