package inventory

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	si "github.com/samurenkoroma/agro-platform/internal/domain/inventory/aggregate/stock_item"
	"github.com/samurenkoroma/agro-platform/internal/domain/inventory/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type stockItemRepository struct {
	db uow.DB
}

func NewStockItemRepository(db uow.DB) repository.StockItemRepository {
	return &stockItemRepository{db: db}
}

func (r *stockItemRepository) Save(ctx context.Context, item *si.StockItem) error {
	metadataJSON, err := json.Marshal(item.Metadata)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}

	const q = `
		INSERT INTO inventory.stock_items (
			id, owner_id, name, sku, category, kind,
			quantity, unit, min_quantity, unit_cost,
			batch_number, expiry_date, location,
			source_bill_id, source_batch_id, notes, metadata,
			created_at, updated_at, archived_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10,
			$11, $12, $13,
			$14, $15, $16, $17,
			$18, $19, $20
		)
		ON CONFLICT (id) DO UPDATE SET
			name            = EXCLUDED.name,
			sku             = EXCLUDED.sku,
			category        = EXCLUDED.category,
			kind            = EXCLUDED.kind,
			quantity        = EXCLUDED.quantity,
			unit            = EXCLUDED.unit,
			min_quantity    = EXCLUDED.min_quantity,
			unit_cost       = EXCLUDED.unit_cost,
			batch_number    = EXCLUDED.batch_number,
			expiry_date     = EXCLUDED.expiry_date,
			location        = EXCLUDED.location,
			source_bill_id  = EXCLUDED.source_bill_id,
			source_batch_id = EXCLUDED.source_batch_id,
			notes           = EXCLUDED.notes,
			metadata        = EXCLUDED.metadata,
			archived_at     = EXCLUDED.archived_at,
			updated_at      = now()
	`

	_, err = r.db.Exec(ctx, q,
		item.ID, item.OwnerID, item.Name, item.SKU, string(item.Category), string(item.Kind),
		item.Quantity, string(item.Unit), item.MinQuantity, item.UnitCost,
		item.BatchNumber, item.ExpiryDate, item.Location,
		item.SourceBillID, item.SourceBatchID, item.Notes, metadataJSON,
		item.CreatedAt, item.UpdatedAt, item.ArchivedAt,
	)
	return err
}

func (r *stockItemRepository) GetByID(ctx context.Context, id, ownerID vo.ID) (*si.StockItem, error) {
	const q = `
		SELECT id, owner_id, name, sku, category, kind,
		       quantity, unit, min_quantity, unit_cost,
		       batch_number, expiry_date, location,
		       source_bill_id, source_batch_id, notes, metadata,
		       created_at, updated_at, archived_at
		FROM inventory.stock_items
		WHERE id = $1 AND owner_id = $2
	`
	item, err := scanStockItem(r.db.QueryRow(ctx, q, id, ownerID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return item, err
}

func (r *stockItemRepository) List(ctx context.Context, filter repository.StockItemFilter) ([]*si.StockItem, error) {
	q := `
		SELECT id, owner_id, name, sku, category, kind,
		       quantity, unit, min_quantity, unit_cost,
		       batch_number, expiry_date, location,
		       source_bill_id, source_batch_id, notes, metadata,
		       created_at, updated_at, archived_at
		FROM inventory.stock_items
		WHERE owner_id = $1
	`
	args := []any{filter.OwnerID}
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

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*si.StockItem, 0)
	for rows.Next() {
		item, err := scanStockItem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *stockItemRepository) Archive(ctx context.Context, id vo.ID) error {
	const q = `
		UPDATE inventory.stock_items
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

func scanStockItem(row interface{ Scan(...any) error }) (*si.StockItem, error) {
	var (
		item         si.StockItem
		sku          sql.NullString
		categoryStr  string
		kindStr      string
		unitStr      string
		minQty       sql.NullFloat64
		unitCost     sql.NullFloat64
		batchNumber  sql.NullString
		expiryDate   sql.NullTime
		location     sql.NullString
		sourceBill   sql.NullString
		sourceBatch  sql.NullString
		notes        sql.NullString
		metadataJSON []byte
		archivedAt   sql.NullTime
	)
	if err := row.Scan(
		&item.ID, &item.OwnerID, &item.Name, &sku, &categoryStr, &kindStr,
		&item.Quantity, &unitStr, &minQty, &unitCost,
		&batchNumber, &expiryDate, &location,
		&sourceBill, &sourceBatch, &notes, &metadataJSON,
		&item.CreatedAt, &item.UpdatedAt, &archivedAt,
	); err != nil {
		return nil, err
	}
	item.Category = si.Category(categoryStr)
	item.Kind = si.Kind(kindStr)
	item.Unit = si.Unit(unitStr)
	if sku.Valid {
		item.SKU = &sku.String
	}
	if minQty.Valid {
		v := minQty.Float64
		item.MinQuantity = &v
	}
	if unitCost.Valid {
		v := unitCost.Float64
		item.UnitCost = &v
	}
	if batchNumber.Valid {
		item.BatchNumber = &batchNumber.String
	}
	if expiryDate.Valid {
		t := expiryDate.Time
		item.ExpiryDate = &t
	}
	if location.Valid {
		item.Location = &location.String
	}
	if sourceBill.Valid {
		v := vo.ID(sourceBill.String)
		item.SourceBillID = &v
	}
	if sourceBatch.Valid {
		v := vo.ID(sourceBatch.String)
		item.SourceBatchID = &v
	}
	if notes.Valid {
		item.Notes = &notes.String
	}
	if archivedAt.Valid {
		t := archivedAt.Time
		item.ArchivedAt = &t
	}
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &item.Metadata); err != nil {
			return nil, err
		}
	}
	return &item, nil
}
