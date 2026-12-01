package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	entity "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type cultivatedItemRepository struct {
	db uow.DB
}

func NewCultivatedItemRepository(db uow.DB) repository.CultivatedItemRepository {
	return &cultivatedItemRepository{db: db}
}

// Save — upsert агрегата. growing_profile сериализуется через type switch.
func (r *cultivatedItemRepository) Save(ctx context.Context, entity *entity.CultivatedItem) error {
	var profileJSON []byte // ← nil, если профиль nil

	if entity.GrowingProfile != nil {
		var err error
		profileJSON, err = marshalGrowingProfile(entity.GrowingProfile)
		if err != nil {
			return fmt.Errorf("marshal growing_profile: %w", err)
		}
	}

	metadataJSON, err := json.Marshal(entity.Metadata)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}

	const q = `
        INSERT INTO catalog.cultivated_items (
            id, name, latin_name, kind, category, family,
            description, growing_profile, metadata, archived_at,
            created_at, updated_at
        ) VALUES (
            $1, $2, $3, $4, $5, $6,
            $7, $8, $9, $10,
            $11, $12
        )
        ON CONFLICT (id) DO UPDATE SET
            name            = EXCLUDED.name,
            latin_name      = EXCLUDED.latin_name,
            kind            = EXCLUDED.kind,
            category        = EXCLUDED.category,
            family          = EXCLUDED.family,
            description     = EXCLUDED.description,
            growing_profile = EXCLUDED.growing_profile,
            metadata        = EXCLUDED.metadata,
            archived_at     = EXCLUDED.archived_at,
            updated_at      = now()
    `

	_, err = r.db.Exec(ctx, q,
		entity.ID,
		entity.Name,
		entity.LatinName,
		string(entity.Kind),
		string(entity.Category),
		entity.Family,
		entity.Description,
		profileJSON, // ← nil → NULL в БД
		metadataJSON,
		entity.ArchivedAt,
		entity.CreatedAt,
		entity.UpdatedAt,
	)
	return err
}

// GetByID — восстанавливает агрегат. growing_profile распаковывается по kind.
func (r *cultivatedItemRepository) GetByID(ctx context.Context, id vo.ID) (*entity.CultivatedItem, error) {
	const q = `
        SELECT id, name, latin_name, kind, category, family,
               growing_profile, metadata, archived_at, created_at, updated_at
        FROM catalog.cultivated_items
        WHERE id = $1
    `

	row := r.db.QueryRow(ctx, q, id)
	return scanItem(row)
}

// GetByKind — все неудалённые items заданного kind.
func (r *cultivatedItemRepository) GetByKind(ctx context.Context, kind entity.Kind) ([]*entity.CultivatedItem, error) {
	const q = `
        SELECT id, name, latin_name, kind, category, family,
               growing_profile, metadata, archived_at, created_at, updated_at
        FROM catalog.cultivated_items
        WHERE kind = $1 AND archived_at IS NULL
        ORDER BY name
    `

	rows, err := r.db.Query(ctx, q, string(kind))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return collectItems(rows)
}

// GetAll — все неудалённые.
func (r *cultivatedItemRepository) GetAll(ctx context.Context) ([]*entity.CultivatedItem, error) {
	const q = `
        SELECT id, name, latin_name, kind, category, family,
               growing_profile, metadata, archived_at, created_at, updated_at
        FROM catalog.cultivated_items
        WHERE archived_at IS NULL
        ORDER BY kind, name
    `

	rows, err := r.db.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return collectItems(rows)
}

// Exists — проверка по имени (без учёта регистра, среди неудалённых).
func (r *cultivatedItemRepository) Exists(ctx context.Context, name string) (bool, error) {
	const q = `
        SELECT EXISTS(
            SELECT 1 FROM catalog.cultivated_items
            WHERE lower(name) = lower($1) AND archived_at IS NULL
        )
    `
	var exists bool
	err := r.db.QueryRow(ctx, q, name).Scan(&exists)
	return exists, err
}

// Archive — мягкое удаление.
func (r *cultivatedItemRepository) Archive(ctx context.Context, id vo.ID) error {
	const q = `
        UPDATE catalog.cultivated_items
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
func scanItem(row pgx.Row) (*entity.CultivatedItem, error) {
	var (
		id, name, kind, category, family string
		latinName                        sql.NullString
		profileJSON                      []byte // ← nil, если NULL
		metadataJSON                     []byte
		archivedAt                       sql.NullTime
		createdAt, updatedAt             sql.NullTime
	)

	err := row.Scan(
		&id, &name, &latinName, &kind, &category, &family,
		&profileJSON, &metadataJSON, &archivedAt, &createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}

	var profile entity.GrowingProfile // ← nil по умолчанию
	if profileJSON != nil {
		profile, err = unmarshalGrowingProfile(entity.Kind(kind), profileJSON)
		if err != nil {
			return nil, err
		}
	}

	var metadata vo.Metadata
	if err := json.Unmarshal(metadataJSON, &metadata); err != nil {
		return nil, err
	}

	item := &entity.CultivatedItem{
		ID:             vo.ID(id),
		Name:           name,
		LatinName:      nullableString(latinName),
		Kind:           entity.Kind(kind),
		Category:       entity.Category(category),
		Family:         family,
		GrowingProfile: profile, // ← nil или заполненный
		Metadata:       metadata,
		CreatedAt:      createdAt.Time,
		UpdatedAt:      updatedAt.Time,
	}
	if archivedAt.Valid {
		t := archivedAt.Time
		item.ArchivedAt = &t
	}
	return item, nil
}

func collectItems(rows pgx.Rows) ([]*entity.CultivatedItem, error) {
	var items []*entity.CultivatedItem
	for rows.Next() {
		item, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// marshalGrowingProfile — type switch по конкретному типу, обёртка в ключ.
func marshalGrowingProfile(p entity.GrowingProfile) ([]byte, error) {
	switch profile := p.(type) {
	case entity.AgronomyProfile:
		return json.Marshal(map[string]any{"agronomy": profile})
	case entity.MycologyProfile:
		return json.Marshal(map[string]any{"mycology": profile})
	case entity.HusbandryProfile:
		return json.Marshal(map[string]any{"husbandry": profile})
	default:
		return nil, fmt.Errorf("unknown growing profile type: %T", p)
	}
}

// unmarshalGrowingProfile — type switch по kind, распаковка из ключа.
func unmarshalGrowingProfile(kind entity.Kind, raw []byte) (entity.GrowingProfile, error) {
	switch kind {
	case entity.KindPlant:
		var wrapper struct {
			Agronomy entity.AgronomyProfile `json:"agronomy"`
		}
		if err := json.Unmarshal(raw, &wrapper); err != nil {
			return nil, err
		}
		return wrapper.Agronomy, nil
	case entity.KindMushroom:
		var wrapper struct {
			Mycology entity.MycologyProfile `json:"mycology"`
		}
		if err := json.Unmarshal(raw, &wrapper); err != nil {
			return nil, err
		}
		return wrapper.Mycology, nil
	case entity.KindAnimal:
		var wrapper struct {
			Husbandry entity.HusbandryProfile `json:"husbandry"`
		}
		if err := json.Unmarshal(raw, &wrapper); err != nil {
			return nil, err
		}
		return wrapper.Husbandry, nil
	}
	return nil, fmt.Errorf("unknown kind: %s", kind)
}

func nullableString(ns sql.NullString) *string {
	if ns.Valid {
		return &ns.String
	}
	return nil
}
