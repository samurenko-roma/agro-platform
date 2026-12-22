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
	ListHistorical(ctx context.Context, filter RecordFilter) ([]*rec.Record, error)
	NeedUpdate(ctx context.Context, id vo.ID, date time.Time) (bool, time.Time, error)
}
