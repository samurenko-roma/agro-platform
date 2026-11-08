package catalog

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/samurenkoroma/agro-platform/internal/application/uow"

	variantquery "github.com/samurenkoroma/agro-platform/internal/application/queries/catalog/cultivated_variant"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type variantProjection struct {
	db uow.DB
}

func NewVariantProjection(db uow.DB) variantquery.Projection {
	return &variantProjection{db: db}
}

func (p *variantProjection) Get(ctx context.Context, id vo.ID) (*variantquery.Detail, error) {
	const q = `
        SELECT id, cultivated_item_id, name, variant_type, breeder,
               variant_profile, metadata
        FROM catalog.cultivated_variants
        WHERE id = $1 AND archived_at IS NULL
    `

	var (
		rowID, itemID, name, variantType string
		breeder                          sql.NullString
		profileRaw, metadataJSON         []byte
	)

	err := p.db.QueryRow(ctx, q, id).Scan(
		&rowID, &itemID, &name, &variantType, &breeder,
		&profileRaw, &metadataJSON,
	)
	if err != nil {
		return nil, err
	}

	var meta vo.Metadata
	if err := json.Unmarshal(metadataJSON, &meta); err != nil {
		return nil, err
	}

	var profileJSON json.RawMessage
	if profileRaw != nil { // []byte из БД
		profileJSON = json.RawMessage(profileRaw)
	}

	return &variantquery.Detail{
		ID:               vo.ID(rowID),
		CultivatedItemID: vo.ID(itemID),
		Name:             name,
		VariantType:      variantType,
		Breeder:          nullableString(breeder),
		VariantProfile:   profileJSON,
		Metadata:         meta,
	}, nil
}

func (p *variantProjection) List(ctx context.Context, filter variantquery.ListFilter) ([]variantquery.ListItem, error) {
	const q = `
        SELECT
            v.id, v.cultivated_item_id, i.name AS item_name,
            v.name, v.variant_type,
            v.variant_profile #>> '{variety,Maturity,DaysToHarvest}' AS days_to_harvest
        FROM catalog.cultivated_variants v
        JOIN catalog.cultivated_items i ON i.id = v.cultivated_item_id
        WHERE v.archived_at IS NULL
          AND i.archived_at IS NULL
          AND ($1::uuid IS NULL OR v.cultivated_item_id = $1)
          AND ($2::text IS NULL OR v.variant_type = $2)
        ORDER BY i.name, v.name
    `

	rows, err := p.db.Query(ctx, q,
		nullableUUID(filter.CultivatedItemID),
		filter.VariantType,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []variantquery.ListItem{}
	for rows.Next() {
		var (
			id, itemID, itemName, name, variantType string
			daysToHarvest                           sql.NullInt32
		)
		if err := rows.Scan(&id, &itemID, &itemName, &name, &variantType, &daysToHarvest); err != nil {
			return nil, err
		}
		var days *int
		if daysToHarvest.Valid {
			d := int(daysToHarvest.Int32)
			days = &d
		}
		items = append(items, variantquery.ListItem{
			ID:               vo.ID(id),
			CultivatedItemID: vo.ID(itemID),
			ItemName:         itemName,
			Name:             name,
			VariantType:      variantType,
			DaysToHarvest:    days,
		})
	}
	return items, rows.Err()
}

func nullableUUID(id vo.ID) *string {
	if id == "" {
		return nil
	}
	s := string(id)
	return &s
}
