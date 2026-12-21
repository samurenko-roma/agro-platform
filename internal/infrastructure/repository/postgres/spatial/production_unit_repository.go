package spatial

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	pu "github.com/samurenkoroma/agro-platform/internal/domain/spatial/aggregate/production_unit"
	spatial "github.com/samurenkoroma/agro-platform/internal/domain/spatial/repository"
)

type productionUnitRepository struct {
	db uow.DB
}

func NewProductionUnits(db uow.DB) spatial.ProductionUnitRepository {
	return &productionUnitRepository{db: db}
}

func (r *productionUnitRepository) GetNextSequence(ctx context.Context, orgID vo.ID, parentID *vo.ID, unitType pu.ProductionUnitType) (int, error) {
	sql := `SELECT COALESCE(MAX(sequence), 0) + 1
	        FROM spatial.production_units
	        WHERE owner_id = $1
	          AND type = $2
	          AND parent_id IS NOT DISTINCT FROM $3`

	var next int
	err := r.db.QueryRow(ctx, sql, orgID, unitType, parentID).Scan(&next)

	return next, err
}

func (r *productionUnitRepository) ListByOwner(ctx context.Context, ownerID vo.ID) ([]*pu.ProductionUnit, error) {
	query := `SELECT id, owner_id, parent_id, type, status, code, sequence, area,
	                 ST_AsGeoJSON(geometry), properties, created_at, updated_at, archived_at
	          FROM spatial.production_units
	          WHERE owner_id = $1
	          ORDER BY code`

	rows, err := r.db.Query(ctx, query, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]*pu.ProductionUnit, 0)
	for rows.Next() {
		var item pu.ProductionUnit
		var propertiesRaw []byte
		var geometryRaw *string

		if err := rows.Scan(
			&item.ID, &item.OwnerID, &item.ParentID, &item.Type, &item.Status,
			&item.Code, &item.Sequence, &item.Area, &geometryRaw, &propertiesRaw,
			&item.CreatedAt, &item.UpdatedAt, &item.ArchivedAt,
		); err != nil {
			return nil, err
		}
		if propertiesRaw != nil {
			if err := json.Unmarshal(propertiesRaw, &item.Properties); err != nil {
				return nil, err
			}
		}
		if geometryRaw != nil {
			geom, err := vo.GeometryFromJSON([]byte(*geometryRaw))
			if err != nil {
				return nil, err
			}
			item.Geometry = geom
		}
		result = append(result, &item)
	}

	return result, rows.Err()
}
func (r *productionUnitRepository) Save(ctx context.Context, unit *pu.ProductionUnit) error {
	propsJSON, err := json.Marshal(unit.Properties)
	if err != nil {
		return fmt.Errorf("failed to marshal properties: %w", err)
	}

	var geomArg any
	if !unit.Geometry.IsZero() {
		geoJSON, err := json.Marshal(unit.Geometry)
		if err != nil {
			return fmt.Errorf("failed to marshal geometry: %w", err)
		}
		geomArg = string(geoJSON)
	}

	var areaArg any
	if unit.Area != 0 {
		areaArg = unit.Area
	}

	query := `INSERT INTO spatial.production_units(
                     id, owner_id, parent_id, code, sequence, area,
                     status, type, properties, geometry,
                     created_at, updated_at, archived_at
                     ) VALUES(
                         $1, $2, $3, $4, $5,
                         COALESCE($6, ST_Area(geography(ST_GeomFromGeoJSON($10))), 0),
                         $7, $8, $9, ST_GeomFromGeoJSON($10),
                         $11, $12, $13
                     )
				ON CONFLICT(id)
				DO UPDATE SET
					parent_id  = excluded.parent_id,
					code       = excluded.code,
					sequence   = excluded.sequence,
					area       = COALESCE(excluded.area, ST_Area(geography(excluded.geometry)), 0),
					status     = excluded.status,
					type       = excluded.type,
					properties = excluded.properties,
					geometry    = COALESCE(excluded.geometry, spatial.production_units.geometry),
					updated_at = excluded.updated_at,
					archived_at = excluded.archived_at`

	_, err = r.db.Exec(ctx, query,
		unit.ID, unit.OwnerID, unit.ParentID, unit.Code, unit.Sequence, areaArg,
		unit.Status, unit.Type, propsJSON, geomArg,
		unit.CreatedAt, unit.UpdatedAt, unit.ArchivedAt,
	)

	return err
}

func (r *productionUnitRepository) GetByID(ctx context.Context, id vo.ID, orgId vo.ID) (*pu.ProductionUnit, error) {
	query := `SELECT id, owner_id, parent_id, type, status, code, sequence, area,
	                 ST_AsGeoJSON(geometry), properties, created_at, updated_at, archived_at, location_id
	          FROM spatial.production_units
	          WHERE id = $1 AND owner_id = $2`

	row := r.db.QueryRow(ctx, query, id, orgId)

	var root pu.ProductionUnit
	var propertiesRaw []byte
	var geometryRaw *string

	err := row.Scan(
		&root.ID,
		&root.OwnerID,
		&root.ParentID,
		&root.Type,
		&root.Status,
		&root.Code,
		&root.Sequence,
		&root.Area,
		&geometryRaw,
		&propertiesRaw,
		&root.CreatedAt,
		&root.UpdatedAt,
		&root.ArchivedAt,
		&root.LocationID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	if propertiesRaw != nil {
		if err := json.Unmarshal(propertiesRaw, &root.Properties); err != nil {
			return nil, err
		}
	}

	if geometryRaw != nil {
		geom, err := vo.GeometryFromJSON([]byte(*geometryRaw))
		if err != nil {
			return nil, err
		}
		root.Geometry = geom
	}

	return &root, nil
}

func (r *productionUnitRepository) GetChildren(ctx context.Context, parentID vo.ID) ([]*pu.ProductionUnit, error) {
	query := `SELECT id, owner_id, parent_id, type, status, code, sequence, area,
	                 ST_AsGeoJSON(geometry), properties, created_at, updated_at, archived_at
	          FROM spatial.production_units
	          WHERE parent_id = $1
	          ORDER BY created_at`

	rows, err := r.db.Query(ctx, query, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]*pu.ProductionUnit, 0)

	for rows.Next() {
		var item pu.ProductionUnit
		var propertiesRaw []byte
		var geometryRaw *string

		err = rows.Scan(
			&item.ID,
			&item.OwnerID,
			&item.ParentID,
			&item.Type,
			&item.Status,
			&item.Code,
			&item.Sequence,
			&item.Area,
			&geometryRaw,
			&propertiesRaw,
			&item.CreatedAt,
			&item.UpdatedAt,
			&item.ArchivedAt,
		)
		if err != nil {
			return nil, err
		}
		if propertiesRaw != nil {
			if err := json.Unmarshal(propertiesRaw, &item.Properties); err != nil {
				return nil, err
			}
		}
		if geometryRaw != nil {
			geom, err := vo.GeometryFromJSON([]byte(*geometryRaw))
			if err != nil {
				return nil, err
			}
			item.Geometry = geom
		}

		result = append(result, &item)
	}

	return result, rows.Err()
}

func (r *productionUnitRepository) Exists(ctx context.Context, id vo.ID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM spatial.production_units WHERE id = $1)`

	var exists bool
	if err := r.db.QueryRow(ctx, query, id).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}
