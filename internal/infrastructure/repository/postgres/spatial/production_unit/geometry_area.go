package productionunit

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type geometryAreaProvider struct {
	db uow.DB
}

func NewGeometryAreaProvider(db uow.DB) *geometryAreaProvider {
	return &geometryAreaProvider{db: db}
}

func (p *geometryAreaProvider) Area(ctx context.Context, geom vo.Geometry) (float64, bool, error) {
	if geom.IsZero() {
		return 0, false, nil
	}
	geoJSON, err := json.Marshal(geom)
	if err != nil {
		return 0, false, fmt.Errorf("marshal geometry: %w", err)
	}

	const q = `SELECT ST_Area(geography(ST_GeomFromGeoJSON($1)))`

	var area float64
	if err := p.db.QueryRow(ctx, q, string(geoJSON)).Scan(&area); err != nil {
		return 0, false, err
	}
	return area, true, nil
}
