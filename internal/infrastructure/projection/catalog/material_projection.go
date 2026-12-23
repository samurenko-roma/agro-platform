package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	mq "github.com/samurenkoroma/agro-platform/internal/application/queries/catalog/material"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/projection"
)

type materialProjection struct{ db uow.DB }

func NewMaterialProjection(db uow.DB) mq.Projection {
	return &materialProjection{db: db}
}

func (p *materialProjection) Get(ctx context.Context, id, ownerID vo.ID) (*mq.Detail, error) {
	const q = `
		SELECT id, type, name, brand, category, profile, metadata,
		       created_at, updated_at, archived_at
		FROM catalog.materials
		WHERE id = $1 AND owner_id = $2
	`
	var (
		d        mq.Detail
		brand    sql.NullString
		category sql.NullString
		profile  []byte
		metadata []byte
		archived sql.NullTime
	)
	err := p.db.QueryRow(ctx, q, id, ownerID).Scan(
		&d.ID, &d.Type, &d.Name, &brand, &category, &profile, &metadata,
		&d.CreatedAt, &d.UpdatedAt, &archived,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, projection.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if brand.Valid {
		d.Brand = &brand.String
	}
	if category.Valid {
		d.Category = &category.String
	}
	if archived.Valid {
		t := archived.Time
		d.ArchivedAt = &t
	}
	if len(profile) > 0 {
		d.Profile = json.RawMessage(profile)
	}
	if len(metadata) > 0 {
		_ = json.Unmarshal(metadata, &d.Metadata)
	}
	return &d, nil
}

func (p *materialProjection) List(ctx context.Context, ownerID vo.ID, filter mq.ListFilter) ([]mq.ListItem, error) {
	q := `
		SELECT id, type, name, brand, category
		FROM catalog.materials
		WHERE owner_id = $1
	`
	args := []any{ownerID}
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

	rows, err := p.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]mq.ListItem, 0)
	for rows.Next() {
		var (
			it       mq.ListItem
			brand    sql.NullString
			category sql.NullString
		)
		if err := rows.Scan(&it.ID, &it.Type, &it.Name, &brand, &category); err != nil {
			return nil, err
		}
		if brand.Valid {
			it.Brand = &brand.String
		}
		if category.Valid {
			it.Category = &category.String
		}
		out = append(out, it)
	}
	return out, rows.Err()
}
