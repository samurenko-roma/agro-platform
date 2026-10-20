package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	entity "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_variant"
	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type cultivatedVariantRepository struct {
	db uow.DB
}

func NewCultivatedVariantRepository(db uow.DB) repository.CultivatedVariantRepository {
	return &cultivatedVariantRepository{db: db}
}

func (r *cultivatedVariantRepository) Save(ctx context.Context, root *entity.CultivatedVariant) error {
	var profileJSON []byte // ← nil, если профиль nil

	if root.VariantProfile != nil {
		var err error
		profileJSON, err = marshalVariantProfile(root.VariantProfile)
		if err != nil {
			return fmt.Errorf("marshal variant_profile: %w", err)
		}
	}

	metadataJSON, err := json.Marshal(root.Metadata)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}

	const q = `
        INSERT INTO catalog.cultivated_variants (
            id, cultivated_item_id, name, variant_type, breeder,
            variant_profile, metadata, archived_at, created_at, updated_at
        ) VALUES (
            $1, $2, $3, $4, $5,
            $6, $7, $8, $9, $10
        )
        ON CONFLICT (id) DO UPDATE SET
            name             = EXCLUDED.name,
            variant_type     = EXCLUDED.variant_type,
            breeder          = EXCLUDED.breeder,
            variant_profile  = EXCLUDED.variant_profile,
            metadata         = EXCLUDED.metadata,
            archived_at      = EXCLUDED.archived_at,
            updated_at       = now()
    `

	_, err = r.db.Exec(ctx, q,
		root.ID,
		root.CultivatedItemID,
		root.Name,
		string(root.VariantType),
		root.Breeder,
		profileJSON,
		metadataJSON,
		root.ArchivedAt,
		root.CreatedAt,
		root.UpdatedAt,
	)
	return err
}

func (r *cultivatedVariantRepository) GetByID(ctx context.Context, id vo.ID) (*entity.CultivatedVariant, error) {
	const q = `
        SELECT id, cultivated_item_id, name, variant_type, breeder,
               variant_profile, metadata, archived_at, created_at, updated_at
        FROM catalog.cultivated_variants
        WHERE id = $1
    `
	return scanVariant(r.db.QueryRow(ctx, q, id))
}

func (r *cultivatedVariantRepository) GetByItem(ctx context.Context, itemID vo.ID) ([]*entity.CultivatedVariant, error) {
	const q = `
        SELECT id, cultivated_item_id, name, variant_type, breeder,
               variant_profile, metadata, archived_at, created_at, updated_at
        FROM catalog.cultivated_variants
        WHERE cultivated_item_id = $1 AND archived_at IS NULL
        ORDER BY name
    `
	rows, err := r.db.Query(ctx, q, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectVariants(rows)
}

func (r *cultivatedVariantRepository) GetByType(ctx context.Context, variantType entity.VariantType) ([]*entity.CultivatedVariant, error) {
	const q = `
        SELECT id, cultivated_item_id, name, variant_type, breeder,
               variant_profile, metadata, archived_at, created_at, updated_at
        FROM catalog.cultivated_variants
        WHERE variant_type = $1 AND archived_at IS NULL
        ORDER BY name
    `
	rows, err := r.db.Query(ctx, q, string(variantType))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectVariants(rows)
}

func (r *cultivatedVariantRepository) Exists(ctx context.Context, name string, itemID vo.ID) (bool, error) {
	const q = `
        SELECT EXISTS(
            SELECT 1 FROM catalog.cultivated_variants
            WHERE cultivated_item_id = $1
              AND lower(name) = lower($2)
              AND archived_at IS NULL
        )
    `
	var exists bool
	err := r.db.QueryRow(ctx, q, itemID, name).Scan(&exists)
	return exists, err
}

func (r *cultivatedVariantRepository) Archive(ctx context.Context, id vo.ID) error {
	const q = `
        UPDATE catalog.cultivated_variants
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

func scanVariant(row pgx.Row) (*entity.CultivatedVariant, error) {
	var (
		id, itemID, name, variantType string
		breeder                       sql.NullString
		profileJSON, metadataJSON     []byte
		archivedAt                    sql.NullTime
		createdAt, updatedAt          sql.NullTime
	)

	err := row.Scan(
		&id, &itemID, &name, &variantType, &breeder,
		&profileJSON, &metadataJSON, &archivedAt, &createdAt, &updatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		return nil, err
	}

	profile, err := unmarshalVariantProfile(entity.VariantType(variantType), profileJSON)
	if err != nil {
		return nil, err
	}

	var metadata vo.Metadata
	if err := json.Unmarshal(metadataJSON, &metadata); err != nil {
		return nil, err
	}

	v := &entity.CultivatedVariant{
		ID:               vo.ID(id),
		CultivatedItemID: vo.ID(itemID),
		Name:             name,
		VariantType:      entity.VariantType(variantType),
		Breeder:          nullableString(breeder),
		VariantProfile:   profile,
		Metadata:         metadata,
		CreatedAt:        createdAt.Time,
		UpdatedAt:        updatedAt.Time,
	}
	if archivedAt.Valid {
		t := archivedAt.Time
		v.ArchivedAt = &t
	}
	return v, nil
}

func collectVariants(rows pgx.Rows) ([]*entity.CultivatedVariant, error) {
	var variants []*entity.CultivatedVariant
	for rows.Next() {
		v, err := scanVariant(rows)
		if err != nil {
			return nil, err
		}
		variants = append(variants, v)
	}
	return variants, rows.Err()
}

func marshalVariantProfile(p entity.VariantProfile) ([]byte, error) {
	switch profile := p.(type) {
	case entity.VarietyProfile:
		return json.Marshal(map[string]any{"variety": profile})
	case entity.BreedProfile:
		return json.Marshal(map[string]any{"breed": profile})
	case entity.StrainProfile:
		return json.Marshal(map[string]any{"strain": profile})
	default:
		return nil, fmt.Errorf("unknown variant profile type: %T", p)
	}
}

func unmarshalVariantProfile(t entity.VariantType, raw []byte) (entity.VariantProfile, error) {
	switch t {
	case entity.VariantTypeVariety:
		var wrapper struct {
			Variety entity.VarietyProfile `json:"variety"`
		}
		if err := json.Unmarshal(raw, &wrapper); err != nil {
			return nil, err
		}
		return wrapper.Variety, nil
	case entity.VariantTypeBreed:
		var wrapper struct {
			Breed entity.BreedProfile `json:"breed"`
		}
		if err := json.Unmarshal(raw, &wrapper); err != nil {
			return nil, err
		}
		return wrapper.Breed, nil
	case entity.VariantTypeStrain:
		var wrapper struct {
			Strain entity.StrainProfile `json:"strain"`
		}
		if err := json.Unmarshal(raw, &wrapper); err != nil {
			return nil, err
		}
		return wrapper.Strain, nil
	}
	return nil, fmt.Errorf("unknown variant_type: %s", t)
}
