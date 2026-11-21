package location

import (
	"math"
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

// CellSize — размер квадрата (ячейки) в градусах.
// 0.1° ≈ 11.1 км по широте, ~7.9 км по долготе на широте 45°.
// Совпадает с глобальным разрешением Open-Meteo (~11 км).
// Если понадобится точнее (теплицы, горы) — 0.05° (~5.5 км).
const CellSize = 0.1

// SnapToCell — снапит координаты к центру квадрата CellSize.
func SnapToCell(lat, lon float64) (cellLat, cellLon float64) {
	return math.Round(lat/CellSize) * CellSize,
		math.Round(lon/CellSize) * CellSize
}

// Location — ячейка (квадрат) погоды.
// Одна запись на квадрат CellSize, независимо от организации/участка.
type Location struct {
	ev.BaseAggregate
	ID        vo.ID
	Cell      vo.Geometry // Point(4326), центр квадрата
	CreatedAt time.Time
	UpdatedAt time.Time
}

// New создаёт ячейку по координатам (снапит к CellSize).
func New(lat, lon float64) (*Location, error) {
	cellLat, cellLon := SnapToCell(lat, lon)
	geom, err := vo.NewPoint(cellLon, cellLat) // GeoJSON: [lon, lat]
	if err != nil {
		return nil, err
	}
	now := time.Now()
	loc := &Location{
		ID:        vo.NewID(),
		Cell:      geom,
		CreatedAt: now,
		UpdatedAt: now,
	}
	loc.AddEvent(NewLocationCreated(loc.ID))
	return loc, nil
}

// CellCoords — координаты центра ячейки (lat, lon).
func (l *Location) CellCoords() (lat, lon float64, err error) {
	return l.Cell.PointCoords()
}
