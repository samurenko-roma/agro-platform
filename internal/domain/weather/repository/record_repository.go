package repository

import (
	"context"
	"time"

	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	rec "github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/record"
)

type RecordFilter struct {
	LocationID *vo.ID
	Kind       *rec.Kind
	From       *time.Time
	To         *time.Time
	Limit      int
}

type RecordRepository interface {
	Save(ctx context.Context, r *rec.Record) error
	SaveBatch(ctx context.Context, records []*rec.Record) error
	GetLatestCurrent(ctx context.Context, locationID vo.ID) (*rec.Record, error)
	ListForecast(ctx context.Context, locationID vo.ID, from time.Time) ([]*rec.Record, error)
	ListHistorical(ctx context.Context, filter RecordFilter) ([]*rec.Record, error)
	NeedUpdate(ctx context.Context, id vo.ID, date time.Time) (bool, time.Time, error)
}
