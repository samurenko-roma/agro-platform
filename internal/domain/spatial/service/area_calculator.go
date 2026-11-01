package service

import (
	"context"

	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	pu "github.com/samurenkoroma/agro-platform/internal/domain/spatial/aggregate/production_unit"
)

// GeometryAreaProvider — доступ к PostGIS ST_Area для Polygon/MultiPolygon.
// Реализация живёт в репозитории (инфраструктура), домен зависит только
// от интерфейса.
type GeometryAreaProvider interface {
	// Area возвращает площадь geometry в м².
	// ok=false — geometry не площадная (Point/LineString) или пустая.
	Area(ctx context.Context, geom vo.Geometry) (area float64, ok bool, err error)
}

// AreaCalculator — политика вычисления площади ProductionUnit.
// Агрегат Area не вычисляет; это делает сервис при создании/обновлении.
type AreaCalculator interface {
	// Calculate возвращает площадь в м².
	// ok=false — тип не площадной или недостаточно данных (тогда Area не трогаем).
	Calculate(ctx context.Context, unit *pu.ProductionUnit) (area float64, ok bool, err error)
}

type DefaultAreaCalculator struct {
	geometryArea GeometryAreaProvider
}

func NewDefaultAreaCalculator(geometryArea GeometryAreaProvider) *DefaultAreaCalculator {
	return &DefaultAreaCalculator{geometryArea: geometryArea}
}

// areaBearingTypes — типы, для которых площадь осмысленна.
// Остальные (ROW, SLOT, POT, TRAY, NFT_CHANNEL, DWC_TANK, AEROPONIC_CHAMBER)
// площадь не вычисляют.
var areaBearingTypes = map[pu.ProductionUnitType]bool{
	pu.Field:          true,
	pu.Plot:           true,
	pu.Block:          true,
	pu.Bed:            true,
	pu.Greenhouse:     true,
	pu.GreenhouseZone: true,
	pu.Rack:           true,
	pu.Shelf:          true,
	pu.VerticalTower:  true,
	pu.Container:      true,
	pu.Storage:        true,
	pu.Reservoir:      true,
}

func (c *DefaultAreaCalculator) Calculate(ctx context.Context, unit *pu.ProductionUnit) (float64, bool, error) {
	if unit == nil {
		return 0, false, nil
	}
	if !areaBearingTypes[unit.Type] {
		return 0, false, nil
	}

	// Приоритет 1: polygon/multipolygon geometry → PostGIS ST_Area.
	if c.geometryArea != nil && unit.Geometry.Type != "" {
		switch unit.Geometry.Type {
		case vo.GeometryPolygon, vo.GeometryMultiPolygon:
			area, ok, err := c.geometryArea.Area(ctx, unit.Geometry)
			if err != nil {
				return 0, false, err
			}
			if ok {
				return area, true, nil
			}
		}
	}

	// Приоритет 2: прямоугольник по Dimensions (w*l).
	if unit.Properties != nil && unit.Properties.Dimensions != nil {
		d := unit.Properties.Dimensions
		if d.Width != nil && d.Length != nil {
			w, l := *d.Width, *d.Length
			if w < 0 || l < 0 {
				return 0, false, nil
			}
			return w * l, true, nil
		}
	}

	return 0, false, nil
}
