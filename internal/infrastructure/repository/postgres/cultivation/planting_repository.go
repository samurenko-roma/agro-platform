package cultivation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	pl "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/planting"
	"github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type plantingRepository struct {
	db uow.DB
}

func NewPlantingRepository(db uow.DB) repository.PlantingRepository {
	return &plantingRepository{db: db}
}

func (r *plantingRepository) Save(ctx context.Context, p *pl.Planting) error {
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
		INSERT INTO cultivation.plantings (
			id, owner_id, production_unit_id, cultivated_item_id, cultivated_variant_id,
			plan_id, status, planted_at, expected_harvest_at, actual_harvest_at, completed_at,
			seeds_count, seeds_weight_g, plant_count, area_m2, spacing, stages,
			water_liters, fertilizer_kg, total_cost, harvested_weight_kg, harvested_count,
			notes, metadata, created_at, updated_at, archived_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10, $11,
			$12, $13, $14, $15, $16, $17,
			$18, $19, $20, $21, $22,
			$23, $24, $25, $26, $27
		)
		ON CONFLICT (id) DO UPDATE SET
			cultivated_item_id    = EXCLUDED.cultivated_item_id,
			cultivated_variant_id = EXCLUDED.cultivated_variant_id,
			plan_id               = EXCLUDED.plan_id,
			status                = EXCLUDED.status,
			planted_at            = EXCLUDED.planted_at,
			expected_harvest_at   = EXCLUDED.expected_harvest_at,
			actual_harvest_at     = EXCLUDED.actual_harvest_at,
			completed_at          = EXCLUDED.completed_at,
			seeds_count           = EXCLUDED.seeds_count,
			seeds_weight_g        = EXCLUDED.seeds_weight_g,
			plant_count           = EXCLUDED.plant_count,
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
			updated_at            = now()
	`

	_, err = r.db.Exec(ctx, q,
		p.ID, p.OwnerID, p.ProductionUnitID, p.CultivatedItemID, p.CultivatedVariantID,
		p.PlanID, p.Status, p.PlantedAt, p.ExpectedHarvestAt, p.ActualHarvestAt, p.CompletedAt,
		p.SeedsCount, p.SeedsWeightG, p.PlantCount, p.AreaM2, spacingJSON, stagesJSON,
		p.WaterLiters, p.FertilizerKG, p.TotalCost, p.HarvestedWeightKG, p.HarvestedCount,
		p.Notes, metadataJSON, p.CreatedAt, p.UpdatedAt, p.ArchivedAt,
	)
	return err
}

func (r *plantingRepository) GetByID(ctx context.Context, id vo.ID, ownerID vo.ID) (*pl.Planting, error) {
	const q = `
		SELECT id, owner_id, production_unit_id, cultivated_item_id, cultivated_variant_id,
		       plan_id, status, planted_at, expected_harvest_at, actual_harvest_at, completed_at,
		       seeds_count, seeds_weight_g, plant_count, area_m2, spacing, stages,
		       water_liters, fertilizer_kg, total_cost, harvested_weight_kg, harvested_count,
		       notes, metadata, created_at, updated_at, archived_at
		FROM cultivation.plantings
		WHERE id = $1 AND owner_id = $2
	`
	p, err := scanPlanting(r.db.QueryRow(ctx, q, id, ownerID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

func (r *plantingRepository) List(ctx context.Context, filter repository.PlantingFilter) ([]*pl.Planting, error) {
	q := `
		SELECT id, owner_id, production_unit_id, cultivated_item_id, cultivated_variant_id,
		       plan_id, status, planted_at, expected_harvest_at, actual_harvest_at, completed_at,
		       seeds_count, seeds_weight_g, plant_count, area_m2, spacing, stages,
		       water_liters, fertilizer_kg, total_cost, harvested_weight_kg, harvested_count,
		       notes, metadata, created_at, updated_at, archived_at
		FROM cultivation.plantings
		WHERE owner_id = $1
	`
	args := []any{filter.OwnerID}
	idx := 2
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
	if filter.Status != nil {
		q += fmt.Sprintf(" AND status = $%d", idx)
		args = append(args, string(*filter.Status))
		idx++
	}
	if filter.Archived == nil || !*filter.Archived {
		q += " AND archived_at IS NULL"
	} else {
		q += " AND archived_at IS NOT NULL"
	}
	q += " ORDER BY COALESCE(planted_at, created_at) DESC"

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*pl.Planting, 0)
	for rows.Next() {
		p, err := scanPlanting(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *plantingRepository) Archive(ctx context.Context, id vo.ID) error {
	const q = `
		UPDATE cultivation.plantings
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

func scanPlanting(row interface{ Scan(...any) error }) (*pl.Planting, error) {
	var (
		p            pl.Planting
		spacingJSON  []byte
		stagesJSON   []byte
		metadataJSON []byte
	)
	if err := row.Scan(
		&p.ID, &p.OwnerID, &p.ProductionUnitID, &p.CultivatedItemID, &p.CultivatedVariantID,
		&p.PlanID, &p.Status, &p.PlantedAt, &p.ExpectedHarvestAt, &p.ActualHarvestAt, &p.CompletedAt,
		&p.SeedsCount, &p.SeedsWeightG, &p.PlantCount, &p.AreaM2, &spacingJSON, &stagesJSON,
		&p.WaterLiters, &p.FertilizerKG, &p.TotalCost, &p.HarvestedWeightKG, &p.HarvestedCount,
		&p.Notes, &metadataJSON, &p.CreatedAt, &p.UpdatedAt, &p.ArchivedAt,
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
