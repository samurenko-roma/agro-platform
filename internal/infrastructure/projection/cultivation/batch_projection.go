package cultivation

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/jackc/pgx/v5"
	batchQ "github.com/samurenkoroma/agro-platform/internal/application/queries/cultivation/batch"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	batch "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/projection"
)

type batchProjection struct{ db uow.DB }

func NewBatchProjection(db uow.DB) batchQ.Projection {
	return &batchProjection{db: db}
}

func (p *batchProjection) Get(ctx context.Context, id vo.ID, ownerID vo.ID) (*batchQ.Detail, error) {
	const q = `
		SELECT id, production_unit_id, cultivated_item_id, cultivated_variant_id,
		       plan_id, status, started_at, expected_harvest_at, actual_harvest_at, completed_at,
		       seeds_count, seeds_weight_g, count, area_m2, spacing, stages,
		       water_liters, fertilizer_kg, total_cost, harvested_weight_kg, harvested_count,
		       notes, metadata, created_at, updated_at, archived_at
		FROM cultivation.batches
		WHERE id = $1 AND owner_id = $2
	`
	var d batchQ.Detail
	var spacingJSON, stagesJSON, metadataJSON []byte
	err := p.db.QueryRow(ctx, q, id, ownerID).Scan(
		&d.ID, &d.ProductionUnitID, &d.CultivatedItemID, &d.CultivatedVariantID,
		&d.PlanID, &d.Status, &d.StartedAt, &d.ExpectedHarvestAt, &d.ActualHarvestAt, &d.CompletedAt,
		&d.SeedsCount, &d.SeedsWeightG, &d.PlantCount, &d.AreaM2, &spacingJSON, &stagesJSON,
		&d.WaterLiters, &d.FertilizerKG, &d.TotalCost, &d.HarvestedWeightKG, &d.HarvestedCount,
		&d.Notes, &metadataJSON, &d.CreatedAt, &d.UpdatedAt, &d.ArchivedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, projection.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if len(spacingJSON) > 0 {
		var s batch.Spacing
		_ = json.Unmarshal(spacingJSON, &s)
		d.Spacing = &s
	}
	d.Stages = make([]batch.Stage, 0)
	if len(stagesJSON) > 0 {
		_ = json.Unmarshal(stagesJSON, &d.Stages)
	}
	if len(metadataJSON) > 0 {
		_ = json.Unmarshal(metadataJSON, &d.Metadata)
	}
	return &d, nil
}

func (p *batchProjection) List(ctx context.Context, ownerID vo.ID, filter batchQ.ListFilter) ([]batchQ.ListItem, error) {
	q := `
		SELECT
			b.id,
			b.production_unit_id,
    COALESCE(NULLIF(parent_pu.properties->'metadata'->>'name', '') || ' / ', '') || COALESCE(pu.properties->'metadata'->>'name', '') AS unit_name,
			pu.code AS unit_code,
			b.cultivated_item_id,
			ci.name AS item_name,
			b.cultivated_variant_id,
			cv.name AS variant_name,
			b.plan_id,
			gp.name AS plan_name,
			b.status,
			b.started_at,
			b.expected_harvest_at,
			b.area_m2
		FROM cultivation.batches b
        JOIN spatial.production_units pu ON pu.id = b.production_unit_id
        LEFT JOIN spatial.production_units parent_pu ON parent_pu.id = pu.parent_id
		JOIN catalog.cultivated_items ci ON ci.id = b.cultivated_item_id
		LEFT JOIN catalog.cultivated_variants cv ON cv.id = b.cultivated_variant_id
		LEFT JOIN cultivation.growing_plans gp ON gp.id = b.plan_id
		WHERE b.owner_id = $1
	`
	args := []any{ownerID}
	idx := 2
	if filter.ProductionUnitID != nil {
		q += " AND b.production_unit_id = $" + strconv.Itoa(idx)
		args = append(args, *filter.ProductionUnitID)
		idx++
	}
	if filter.CultivatedItemID != nil {
		q += " AND b.cultivated_item_id = $" + strconv.Itoa(idx)
		args = append(args, *filter.CultivatedItemID)
		idx++
	}
	if filter.Status != nil {
		q += " AND b.status = $" + strconv.Itoa(idx)
		args = append(args, *filter.Status)
		idx++
		_ = idx
	}
	if filter.Archived == nil || !*filter.Archived {
		q += " AND b.archived_at IS NULL"
	} else {
		q += " AND b.archived_at IS NOT NULL"
	}
	q += " ORDER BY COALESCE(b.started_at, b.created_at) DESC"

	rows, err := p.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]batchQ.ListItem, 0)
	for rows.Next() {
		var (
			it          batchQ.ListItem
			unitName    string
			unitCode    string
			itemName    string
			variantID   *vo.ID
			variantName *string
			planID      *vo.ID
			planName    *string
		)
		if err := rows.Scan(
			&it.ID,
			&it.ProductionUnit.ID, &unitName, &unitCode,
			&it.CultivatedItem.ID, &itemName,
			&variantID, &variantName,
			&planID, &planName,
			&it.Status, &it.StartedAt, &it.ExpectedHarvestAt, &it.AreaM2,
		); err != nil {
			return nil, err
		}

		it.ProductionUnit.Name = unitName
		it.ProductionUnit.Code = unitCode
		it.CultivatedItem.Name = itemName
		if variantID != nil {
			it.CultivatedVariant = &batchQ.CultivatedVariantShort{
				ID:   *variantID,
				Name: derefStr(variantName),
			}
		}
		if planID != nil {
			it.Plan = &batchQ.PlanShort{
				ID:   *planID,
				Name: derefStr(planName),
			}
		}

		out = append(out, it)
	}
	return out, rows.Err()
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
