package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/asset"
	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type assetRepository struct{ db uow.DB }

func NewAssetRepository(db uow.DB) repository.AssetRepository {
	return &assetRepository{db: db}
}

func (r *assetRepository) Save(ctx context.Context, a *asset.CatalogAsset) error {
	profileJSON, err := marshalAssetProfile(a.Type, a.Profile)
	if err != nil {
		return err
	}
	metadataJSON, _ := json.Marshal(a.Metadata)

	const q = `
		INSERT INTO catalog.assets (
			id, owner_id, type, name, brand, category, profile, metadata,
			created_at, updated_at, archived_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		ON CONFLICT (id) DO UPDATE SET
			type = EXCLUDED.type, name = EXCLUDED.name, brand = EXCLUDED.brand,
			category = EXCLUDED.category, profile = EXCLUDED.profile,
			metadata = EXCLUDED.metadata, archived_at = EXCLUDED.archived_at,
			updated_at = now()
	`
	_, err = r.db.Exec(ctx, q,
		a.ID, a.OwnerID, string(a.Type), a.Name, a.Brand, a.Category, profileJSON, metadataJSON,
		a.CreatedAt, a.UpdatedAt, a.ArchivedAt,
	)
	return err
}

func (r *assetRepository) GetByID(ctx context.Context, id, ownerID vo.ID) (*asset.CatalogAsset, error) {
	const q = `SELECT id, owner_id, type, name, brand, category, profile, metadata,
	                  created_at, updated_at, archived_at
	           FROM catalog.assets WHERE id = $1 AND owner_id = $2`
	return scanAsset(r.db.QueryRow(ctx, q, id, ownerID))
}

func (r *assetRepository) List(ctx context.Context, filter repository.AssetFilter) ([]*asset.CatalogAsset, error) {
	q := `SELECT id, owner_id, type, name, brand, category, profile, metadata,
	             created_at, updated_at, archived_at
	      FROM catalog.assets WHERE owner_id = $1`
	args := []any{filter.OwnerID}
	idx := 2
	if filter.Type != nil {
		q += fmt.Sprintf(" AND type = $%d", idx)
		args = append(args, string(*filter.Type))
		idx++
	}
	if filter.Search != nil && *filter.Search != "" {
		q += fmt.Sprintf(" AND lower(name) LIKE lower($%d)", idx)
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
	out := make([]*asset.CatalogAsset, 0)
	for rows.Next() {
		a, err := scanAsset(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *assetRepository) Archive(ctx context.Context, id vo.ID) error {
	const q = `UPDATE catalog.assets SET archived_at = now(), updated_at = now()
	           WHERE id = $1 AND archived_at IS NULL`
	tag, err := r.db.Exec(ctx, q, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func scanAsset(row interface{ Scan(...any) error }) (*asset.CatalogAsset, error) {
	var (
		a        asset.CatalogAsset
		typeStr  string
		brand    sql.NullString
		category sql.NullString
		profile  []byte
		metadata []byte
		archived sql.NullTime
	)
	if err := row.Scan(&a.ID, &a.OwnerID, &typeStr, &a.Name, &brand, &category,
		&profile, &metadata, &a.CreatedAt, &a.UpdatedAt, &archived); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pgx.ErrNoRows
		}
		return nil, err
	}
	a.Type = asset.Type(typeStr)
	if brand.Valid {
		a.Brand = &brand.String
	}
	if category.Valid {
		a.Category = &category.String
	}
	if archived.Valid {
		t := archived.Time
		a.ArchivedAt = &t
	}
	if len(metadata) > 0 {
		_ = json.Unmarshal(metadata, &a.Metadata)
	}

	p, err := unmarshalAssetProfile(a.Type, profile)
	if err != nil {
		return nil, err
	}
	a.Profile = p
	return &a, nil
}

func marshalAssetProfile(t asset.Type, p asset.Profile) ([]byte, error) {
	if p == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(p)
}

func unmarshalAssetProfile(t asset.Type, raw []byte) (asset.Profile, error) {
	var p asset.Profile
	switch t {
	case asset.TypeEquipment:
		var v asset.EquipmentProfile
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		p = v
	case asset.TypeMachinery:
		var v asset.MachineryProfile
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		p = v
	case asset.TypeConsumable:
		var v asset.ConsumableProfile
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		p = v
	case asset.TypeSparePart:
		var v asset.SparePartProfile
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		p = v
	case asset.TypeTool:
		var v asset.ToolProfile
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		p = v
	default:
		return nil, fmt.Errorf("unknown asset type: %s", t)
	}
	return p, nil
}
