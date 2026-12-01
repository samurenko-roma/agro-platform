package inventory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	siq "github.com/samurenkoroma/agro-platform/internal/application/queries/inventory/stock_item"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type stockItemProjection struct{ db uow.DB }

func NewStockItemProjection(db uow.DB) siq.Projection {
	return &stockItemProjection{db: db}
}

func (p *stockItemProjection) Get(ctx context.Context, id, ownerID vo.ID) (*siq.Detail, error) {
	const q = `
		SELECT id, name, sku, category, kind, quantity, unit,
		       min_quantity, unit_cost, batch_number, expiry_date, location,
		       source_bill_id, source_batch_id, notes, created_at, updated_at, archived_at
		FROM inventory.stock_items
		WHERE id = $1 AND owner_id = $2
	`
	var d siq.Detail
	var sku, batchNumber, location, sourceBill, sourceBatch, notes sql.NullString
	var minQty, unitCost sql.NullFloat64
	var expiryDate, archivedAt sql.NullTime
	err := p.db.QueryRow(ctx, q, id, ownerID).Scan(
		&d.ID, &d.Name, &sku, &d.Category, &d.Kind, &d.Quantity, &d.Unit,
		&minQty, &unitCost, &batchNumber, &expiryDate, &location,
		&sourceBill, &sourceBatch, &notes, &d.CreatedAt, &d.UpdatedAt, &archivedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if sku.Valid {
		d.SKU = &sku.String
	}
	if minQty.Valid {
		v := minQty.Float64
		d.MinQuantity = &v
	}
	if unitCost.Valid {
		v := unitCost.Float64
		d.UnitCost = &v
	}
	if batchNumber.Valid {
		d.BatchNumber = &batchNumber.String
	}
	if expiryDate.Valid {
		t := expiryDate.Time
		d.ExpiryDate = &t
	}
	if location.Valid {
		d.Location = &location.String
	}
	if sourceBill.Valid {
		v := vo.ID(sourceBill.String)
		d.SourceBillID = &v
	}
	if sourceBatch.Valid {
		v := vo.ID(sourceBatch.String)
		d.SourceBatchID = &v
	}
	if notes.Valid {
		d.Notes = &notes.String
	}
	if archivedAt.Valid {
		t := archivedAt.Time
		d.ArchivedAt = &t
	}
	return &d, nil
}

func (p *stockItemProjection) List(ctx context.Context, ownerID vo.ID, filter siq.ListFilter) ([]siq.ListItem, error) {
	q := `SELECT id, name, sku, category, kind, quantity, unit, min_quantity, location, expiry_date
	      FROM inventory.stock_items WHERE owner_id = $1`
	args := []any{ownerID}
	idx := 2
	if filter.Category != nil {
		q += fmt.Sprintf(" AND category = $%d", idx)
		args = append(args, string(*filter.Category))
		idx++
	}
	if filter.Kind != nil {
		q += fmt.Sprintf(" AND kind = $%d", idx)
		args = append(args, string(*filter.Kind))
		idx++
	}
	if filter.Search != nil && *filter.Search != "" {
		q += fmt.Sprintf(" AND (lower(name) LIKE lower($%d) OR lower(coalesce(sku,'')) LIKE lower($%d))", idx, idx)
		args = append(args, "%"+*filter.Search+"%")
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
	out := make([]siq.ListItem, 0)
	for rows.Next() {
		var it siq.ListItem
		var sku, location sql.NullString
		var minQty sql.NullFloat64
		var expiryDate sql.NullTime
		if err := rows.Scan(&it.ID, &it.Name, &sku, &it.Category, &it.Kind, &it.Quantity, &it.Unit, &minQty, &location, &expiryDate); err != nil {
			return nil, err
		}
		if sku.Valid {
			it.SKU = &sku.String
		}
		if minQty.Valid {
			v := minQty.Float64
			it.MinQuantity = &v
		}
		if location.Valid {
			it.Location = &location.String
		}
		if expiryDate.Valid {
			t := expiryDate.Time
			it.ExpiryDate = &t
		}
		out = append(out, it)
	}
	return out, rows.Err()
}
