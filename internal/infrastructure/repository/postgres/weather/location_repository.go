package weather

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	loc "github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/location"
	"github.com/samurenkoroma/agro-platform/internal/domain/weather/repository"
)

type locationRepository struct {
	db uow.DB
}

func NewLocationRepository(db uow.DB) repository.LocationRepository {
	return &locationRepository{db: db}
}

func (r *locationRepository) FindAll(ctx context.Context) ([]*loc.Location, error) {
	const q = `
		SELECT id, ST_X(cell), ST_Y(cell), created_at, updated_at
		FROM weather.locations
		ORDER BY id
	`
	rows, err := r.db.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*loc.Location, 0)
	for rows.Next() {
		var (
			id        vo.ID
			lon       float64
			lat       float64
			createdAt time.Time
			updatedAt time.Time
		)
		if err := rows.Scan(&id, &lon, &lat, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		geom, err := vo.NewPoint(lon, lat)
		if err != nil {
			return nil, err
		}
		out = append(out, &loc.Location{
			ID:        id,
			Cell:      geom,
			CreatedAt: createdAt,
			UpdatedAt: updatedAt,
		})
	}
	return out, rows.Err()
}

func (r *locationRepository) FindOrCreateCell(ctx context.Context, lat, lon float64) (*loc.Location, error) {
	cellLat, cellLon := loc.SnapToCell(lat, lon)

	const q = `
		INSERT INTO weather.locations (id, cell, created_at, updated_at)
		VALUES ($1, ST_SetSRID(ST_MakePoint($2, $3), 4326), now(), now())
		ON CONFLICT (cell_lat, cell_lon) DO UPDATE SET updated_at = now()
		RETURNING id, created_at, updated_at
	`

	var (
		id        vo.ID
		createdAt time.Time
		updatedAt time.Time
	)
	if err := r.db.QueryRow(ctx, q, vo.NewID(), cellLon, cellLat).Scan(&id, &createdAt, &updatedAt); err != nil {
		return nil, err
	}

	geom, err := vo.NewPoint(cellLon, cellLat)
	if err != nil {
		return nil, err
	}
	return &loc.Location{
		ID:        id,
		Cell:      geom,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

func (r *locationRepository) GetByID(ctx context.Context, id vo.ID) (*loc.Location, error) {
	const q = `
		SELECT id, ST_X(cell), ST_Y(cell), created_at, updated_at
		FROM weather.locations
		WHERE id = $1
	`
	var (
		gotID     vo.ID
		lon       float64
		lat       float64
		createdAt time.Time
		updatedAt time.Time
	)
	err := r.db.QueryRow(ctx, q, id).Scan(&gotID, &lon, &lat, &createdAt, &updatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	geom, err := vo.NewPoint(lon, lat)
	if err != nil {
		return nil, err
	}
	return &loc.Location{ID: gotID, Cell: geom, CreatedAt: createdAt, UpdatedAt: updatedAt}, nil
}
