package repository

import (
	"context"

	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	loc "github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/location"
)

type LocationRepository interface {
	// FindOrCreateCell — найти ячейку по координатам (snap к CellSize) или создать.
	FindOrCreateCell(ctx context.Context, lat, lon float64) (*loc.Location, error)
	FindAll(ctx context.Context) ([]*loc.Location, error)
	// GetByID — получить ячейку по ID.
	GetByID(ctx context.Context, id vo.ID) (*loc.Location, error)
}
