package spatial

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	productionunit "github.com/samurenkoroma/agro-platform/internal/application/queries/spatial/production_unit"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	pu "github.com/samurenkoroma/agro-platform/internal/domain/spatial/aggregate/production_unit"
	"github.com/samurenkoroma/agro-platform/internal/domain/spatial/repository"
)

type projection struct {
	db uow.DB
}

func New(db uow.DB) productionunit.Projection {
	return &projection{db: db}
}

func (p *projection) Get(ctx context.Context, id vo.ID, ownerId vo.ID) (*productionunit.DTO, error) {
	sql := `SELECT id, parent_id, type, status, code, area,
	               ST_AsGeoJSON(geometry), properties,
	               properties->'metadata'->>'name' AS name
	        FROM spatial.production_units
	        WHERE id = $1 AND owner_id = $2`

	row := p.db.QueryRow(ctx, sql, id, ownerId)

	dto, err := scanDTO(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrPUNotFound // ← маппинг
		}
		return nil, err
	}
	return p.Tree(ctx, &dto.ID)
}

func (p *projection) ListRoots(ctx context.Context, ownerId vo.ID) ([]*productionunit.DTO, error) {
	sql := `
WITH RECURSIVE tree AS (
	SELECT id, parent_id, type, status, code, area, geometry, properties,
	       properties->'metadata'->>'name' AS name
	FROM spatial.production_units
	WHERE owner_id = $1 AND parent_id IS NULL AND archived_at IS NULL

	UNION ALL

	SELECT c.id, c.parent_id, c.type, c.status, c.code, c.area, c.geometry, c.properties,
	       c.properties->'metadata'->>'name' AS name
	FROM spatial.production_units c
	INNER JOIN tree t ON c.parent_id = t.id
	WHERE c.archived_at IS NULL
)
SELECT id, parent_id, type, status, code, area, ST_AsGeoJSON(geometry), properties,
       properties->'metadata'->>'name' AS name
FROM tree
ORDER BY code
`

	rows, err := p.db.Query(ctx, sql, ownerId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type rawNode struct {
		ID         vo.ID
		ParentID   *vo.ID
		Type       string
		Status     string
		Code       string
		Area       float64
		Geometry   *vo.Geometry
		Properties map[string]any
		Name       string
	}

	var nodes []rawNode
	for rows.Next() {
		var item rawNode
		var geometryRaw *string
		var propertiesRaw []byte

		if err := rows.Scan(
			&item.ID, &item.ParentID, &item.Type, &item.Status,
			&item.Code, &item.Area, &geometryRaw, &propertiesRaw, &item.Name,
		); err != nil {
			return nil, err
		}
		if geometryRaw != nil {
			geom, err := vo.GeometryFromJSON([]byte(*geometryRaw))
			if err != nil {
				return nil, err
			}
			item.Geometry = &geom
		}
		if propertiesRaw != nil {
			if err := json.Unmarshal(propertiesRaw, &item.Properties); err != nil {
				return nil, err
			}
		}
		nodes = append(nodes, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Строим карты и собираем деревья от корней (parent_id == nil).
	nodeMap := make(map[vo.ID]rawNode)
	childrenMap := make(map[vo.ID][]vo.ID)
	var rootIDs []vo.ID

	for _, n := range nodes {
		nodeMap[n.ID] = n
		if n.ParentID != nil {
			childrenMap[*n.ParentID] = append(childrenMap[*n.ParentID], n.ID)
		} else {
			rootIDs = append(rootIDs, n.ID)
		}
	}

	var build func(id vo.ID) *productionunit.DTO
	build = func(id vo.ID) *productionunit.DTO {
		n := nodeMap[id]
		result := productionunit.DTO{
			ID:         n.ID,
			ParentID:   n.ParentID,
			Type:       n.Type,
			Status:     n.Status,
			Code:       n.Code,
			Area:       pu.AreaInput{Value: n.Area, Unit: "HECTARE"},
			Geometry:   n.Geometry,
			Properties: n.Properties,
			Name:       n.Name,
			Children:   make([]*productionunit.DTO, 0),
		}
		for _, childID := range childrenMap[id] {
			result.Children = append(result.Children, build(childID))
		}
		return &result
	}

	result := make([]*productionunit.DTO, 0, len(rootIDs))
	for _, rootID := range rootIDs {
		result = append(result, build(rootID))
	}
	return result, nil
}

func (p *projection) Tree(ctx context.Context, rootID *vo.ID) (*productionunit.DTO, error) {
	sql := `
WITH RECURSIVE tree AS (
	SELECT id, parent_id, type, status, code, area, geometry, properties,
	       properties->'metadata'->>'name' AS name
	FROM spatial.production_units
	WHERE (($1::uuid IS NULL AND parent_id IS NULL) OR (id = $1))
	  AND archived_at IS NULL

	UNION ALL

	SELECT c.id, c.parent_id, c.type, c.status, c.code, c.area, c.geometry, c.properties,
	       c.properties->'metadata'->>'name' AS name
	FROM spatial.production_units c
	INNER JOIN tree t ON c.parent_id = t.id
	WHERE c.archived_at IS NULL
)
SELECT id, parent_id, type, status, code, area, ST_AsGeoJSON(geometry), properties,
       properties->'metadata'->>'name' AS name
FROM tree
ORDER BY code
`

	rows, err := p.db.Query(ctx, sql, rootID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type rawNode struct {
		ID         vo.ID
		ParentID   *vo.ID
		Type       string
		Status     string
		Code       string
		Area       float64
		Geometry   *vo.Geometry
		Properties map[string]any
		Name       string
	}

	var nodes []rawNode

	for rows.Next() {
		var item rawNode
		var geometryRaw *string
		var propertiesRaw []byte

		if err := rows.Scan(
			&item.ID, &item.ParentID, &item.Type, &item.Status,
			&item.Code, &item.Area, &geometryRaw, &propertiesRaw, &item.Name,
		); err != nil {
			return nil, err
		}

		if geometryRaw != nil {
			geom, err := vo.GeometryFromJSON([]byte(*geometryRaw))
			if err != nil {
				return nil, err
			}
			item.Geometry = &geom
		}
		if propertiesRaw != nil {
			if err := json.Unmarshal(propertiesRaw, &item.Properties); err != nil {
				return nil, err
			}
		}

		nodes = append(nodes, item)
	}

	if len(nodes) == 0 {
		return nil, repository.ErrPUNotFound
	}

	nodeMap := make(map[vo.ID]rawNode)
	childrenMap := make(map[vo.ID][]vo.ID)

	for _, n := range nodes {
		nodeMap[n.ID] = n
		if n.ParentID != nil {
			childrenMap[*n.ParentID] = append(childrenMap[*n.ParentID], n.ID)
		}
	}

	rootNodeID := nodes[0].ID
	if rootID != nil {
		rootNodeID = *rootID
	} else {
		for _, n := range nodes {
			if n.ParentID == nil {
				rootNodeID = n.ID
				break
			}
		}
	}

	if _, ok := nodeMap[rootNodeID]; !ok {
		return nil, repository.ErrPUNotFound
	}

	var build func(id vo.ID) *productionunit.DTO

	build = func(id vo.ID) *productionunit.DTO {
		n := nodeMap[id]

		result := productionunit.DTO{
			ID:         n.ID,
			ParentID:   n.ParentID,
			Type:       n.Type,
			Status:     n.Status,
			Code:       n.Code,
			Area:       pu.AreaInput{Value: n.Area, Unit: "HECTARE"},
			Geometry:   n.Geometry,
			Properties: n.Properties,
			Name:       n.Name,
			Children:   make([]*productionunit.DTO, 0),
		}

		for _, childID := range childrenMap[id] {
			result.Children = append(result.Children, build(childID))
		}

		return &result
	}

	return build(rootNodeID), nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanDTO(row scanner) (*productionunit.DTO, error) {
	var result productionunit.DTO
	var geometryRaw *string
	var area float64
	var propertiesRaw []byte

	err := row.Scan(
		&result.ID,
		&result.ParentID,
		&result.Type,
		&result.Status,
		&result.Code,
		&area,
		&geometryRaw,
		&propertiesRaw,
		&result.Name,
	)
	if err != nil {
		return nil, err
	}

	result.Area = pu.AreaInput{Value: area, Unit: "HECTARE"}

	if geometryRaw != nil {
		geom, err := vo.GeometryFromJSON([]byte(*geometryRaw))
		if err != nil {
			return nil, err
		}
		result.Geometry = &geom
	}

	if propertiesRaw != nil {
		var props map[string]any
		if err := json.Unmarshal(propertiesRaw, &props); err != nil {
			return nil, err
		}
		result.Properties = props
	}
	return &result, nil
}
