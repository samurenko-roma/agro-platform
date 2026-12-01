package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/material"
	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type materialRepository struct{ db uow.DB }

func NewMaterialRepository(db uow.DB) repository.MaterialRepository {
	return &materialRepository{db: db}
}

func (r *materialRepository) Save(ctx context.Context, m *material.CatalogMaterial) error {
	profileJSON, err := marshalProfile(m.Type, m.Profile)
	if err != nil {
		return err
	}
	metadataJSON, _ := json.Marshal(m.Metadata)

	const q = `
		INSERT INTO catalog.materials (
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
		m.ID, m.OwnerID, string(m.Type), m.Name, m.Brand, m.Category, profileJSON, metadataJSON,
		m.CreatedAt, m.UpdatedAt, m.ArchivedAt,
	)
	return err
}

func (r *materialRepository) GetByID(ctx context.Context, id, ownerID vo.ID) (*material.CatalogMaterial, error) {
	const q = `
		SELECT id, owner_id, type, name, brand, category, profile, metadata,
		       created_at, updated_at, archived_at
		FROM catalog.materials WHERE id = $1 AND owner_id = $2
	`
	return scanMaterial(r.db.QueryRow(ctx, q, id, ownerID))
}

func (r *materialRepository) List(ctx context.Context, filter repository.MaterialFilter) ([]*material.CatalogMaterial, error) {
	q := `SELECT id, owner_id, type, name, brand, category, profile, metadata,
	             created_at, updated_at, archived_at
	      FROM catalog.materials WHERE owner_id = $1`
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
	out := make([]*material.CatalogMaterial, 0)
	for rows.Next() {
		m, err := scanMaterial(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *materialRepository) Archive(ctx context.Context, id vo.ID) error {
	const q = `UPDATE catalog.materials SET archived_at = now(), updated_at = now()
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

func scanMaterial(row interface{ Scan(...any) error }) (*material.CatalogMaterial, error) {
	var (
		m        material.CatalogMaterial
		typeStr  string
		brand    sql.NullString
		category sql.NullString
		profile  []byte
		metadata []byte
		archived sql.NullTime
	)
	if err := row.Scan(&m.ID, &m.OwnerID, &typeStr, &m.Name, &brand, &category,
		&profile, &metadata, &m.CreatedAt, &m.UpdatedAt, &archived); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pgx.ErrNoRows
		}
		return nil, err
	}
	m.Type = material.Type(typeStr)
	if brand.Valid {
		m.Brand = &brand.String
	}
	if category.Valid {
		m.Category = &category.String
	}
	if archived.Valid {
		t := archived.Time
		m.ArchivedAt = &t
	}
	if len(metadata) > 0 {
		_ = json.Unmarshal(metadata, &m.Metadata)
	}

	p, err := unmarshalProfile(m.Type, profile)
	if err != nil {
		return nil, err
	}
	m.Profile = p
	return &m, nil
}

func marshalProfile(t material.Type, p material.Profile) ([]byte, error) {
	if p == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(p)
}

func unmarshalProfile(t material.Type, raw []byte) (material.Profile, error) {
	var p material.Profile
	switch t {
	case material.TypeFertilizer:
		var v material.FertilizerProfile
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		p = v
	case material.TypePesticide:
		var v material.PesticideProfile
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		p = v
	case material.TypeSubstrate:
		var v material.SubstrateProfile
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		p = v
	case material.TypeSoilAmendment:
		var v material.SoilAmendmentProfile
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		p = v
	case material.TypeSeedLot:
		var v material.SeedLotProfile
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		p = v
	case material.TypeFeed:
		var v material.FeedProfile
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		p = v
	case material.TypeMedicine:
		var v material.MedicineProfile
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		p = v
	case material.TypePackaging:
		var v material.PackagingProfile
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		p = v
	case material.TypeBiological:
		var v material.BiologicalProfile
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		p = v
	case material.TypeOther:
		var v material.OtherProfile
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, err
		}
		p = v
	default:
		return nil, fmt.Errorf("unknown material type: %s", t)
	}
	return p, nil
}
