package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/samurenkoroma/agro-platform/internal/application/uow"

	itemquery "github.com/samurenkoroma/agro-platform/internal/application/queries/catalog/cultivated_item"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type itemProjection struct {
	db uow.DB
}

func NewItemProjection(db uow.DB) itemquery.Projection {
	return &itemProjection{db: db}
}

// Get — детальная карточка: item + список вариантов.
func (p *itemProjection) Get(ctx context.Context, id vo.ID) (*itemquery.Detail, error) {
	const q = `
        SELECT
            i.id, i.name, i.latin_name, i.kind, i.category, i.family,
            i.growing_profile, i.metadata,
            COALESCE(
                json_agg(
                    json_build_object(
                        'id',			v.id,
                        'name',			v.name,
                        'variantType',	v.variant_type,
                        'breeder',		v.breeder,
                        'daysToHarvest',v.variant_profile
                                         #>> '{variety,Maturity,DaysToHarvest}'
                    )
                    ORDER BY v.name
                ) FILTER (WHERE v.id IS NOT NULL),
                '[]'::json
            ) AS variants
        FROM catalog.cultivated_items i
        LEFT JOIN catalog.cultivated_variants v
               ON v.cultivated_item_id = i.id
              AND v.archived_at IS NULL
        WHERE i.id = $1 AND i.archived_at IS NULL
        GROUP BY i.id
    `

	var (
		rowID, name, kind, category, family string
		latinName                           sql.NullString
		growingProfile, metadata            []byte
		variantsJSON                        []byte
	)

	err := p.db.QueryRow(ctx, q, id).Scan(
		&rowID, &name, &latinName, &kind, &category, &family,
		&growingProfile, &metadata, &variantsJSON,
	)
	if err != nil {
		return nil, fmt.Errorf("get item: %w", err)
	}

	var variants []itemquery.Variant
	if err := json.Unmarshal(variantsJSON, &variants); err != nil {
		return nil, err
	}

	var meta vo.Metadata
	if err := json.Unmarshal(metadata, &meta); err != nil {
		return nil, err
	}

	var profileRaw json.RawMessage
	if len(growingProfile) > 0 {
		profileRaw = json.RawMessage(growingProfile)
	}

	return &itemquery.Detail{
		ID:             vo.ID(rowID),
		Name:           name,
		LatinName:      nullableString(latinName),
		Kind:           kind,
		Category:       category,
		Family:         family,
		GrowingProfile: profileRaw,
		Metadata:       meta,
		Varieties:      variants,
	}, nil
}

// List — плоский список с количеством вариантов.
func (p *itemProjection) List(ctx context.Context, filter itemquery.ListFilter) ([]itemquery.ListItem, error) {
	const q = `
        SELECT
            i.id, i.name, i.kind, i.category, i.family,
            i.metadata #>> '{imageUrl}' AS image_url,
            COUNT(v.id) FILTER (WHERE v.archived_at IS NULL) AS variants_count
        FROM catalog.cultivated_items i
        LEFT JOIN catalog.cultivated_variants v
               ON v.cultivated_item_id = i.id
        WHERE i.archived_at IS NULL
          AND ($1::text   IS NULL OR i.name ILIKE '%' || $1 || '%')
          AND ($2::text[] IS NULL OR i.category = ANY($2))
          AND ($3::text   IS NULL OR i.kind = $3)
          AND ($4::bool   IS NULL OR (i.archived_at IS NOT NULL) = $4)
        GROUP BY i.id
        ORDER BY i.kind, i.name
    `

	rows, err := p.db.Query(ctx, q,
		filter.Search,
		filter.Category,
		filter.Kind,
		filter.Archived,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []itemquery.ListItem
	for rows.Next() {
		var (
			id, name, kind, category, family string
			imageURL                         sql.NullString
			variantsCount                    int
		)
		if err := rows.Scan(&id, &name, &kind, &category, &family, &imageURL, &variantsCount); err != nil {
			return nil, err
		}
		items = append(items, itemquery.ListItem{
			ID:             vo.ID(id),
			Name:           name,
			Kind:           kind,
			Category:       category,
			Family:         family,
			ImageUrl:       nullableString(imageURL),
			VarietiesCount: uint(variantsCount),
		})
	}
	return items, rows.Err()
}

func nullableString(ns sql.NullString) *string {
	if ns.Valid {
		return &ns.String
	}
	return nil
}
