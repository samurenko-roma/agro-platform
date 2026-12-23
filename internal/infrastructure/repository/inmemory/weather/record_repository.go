package weather

import (
	"context"
	"sort"
	"sync"
	"time"

	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	rec "github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/record"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/weather/repository"
)

type recordRepository struct {
	mu   sync.RWMutex
	byID map[vo.ID]*rec.Record
}

func NewRecordRepository() domain.RecordRepository {
	return &recordRepository{byID: make(map[vo.ID]*rec.Record)}
}

func (r *recordRepository) Save(ctx context.Context, record *rec.Record) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[record.ID] = record
	return nil
}

func (r *recordRepository) SaveBatch(ctx context.Context, records []*rec.Record) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, recItem := range records {
		r.byID[recItem.ID] = recItem
	}
	return nil
}

func (r *recordRepository) ListHistorical(ctx context.Context, filter domain.RecordFilter) ([]*rec.Record, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]*rec.Record, 0)
	for _, item := range r.byID {
		if filter.LocationID != nil && item.LocationID != *filter.LocationID {
			continue
		}
		if filter.Kind != nil && item.Kind != *filter.Kind {
			continue
		}
		if filter.From != nil && item.Timestamp.Before(*filter.From) {
			continue
		}
		if filter.To != nil && item.Timestamp.After(*filter.To) {
			continue
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Timestamp.Before(out[j].Timestamp)
	})
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

func (r *recordRepository) NeedUpdate(ctx context.Context, id vo.ID, date time.Time) (bool, time.Time, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Ищем последнюю запись по локации на эту дату.
	var latest time.Time
	found := false
	for _, item := range r.byID {
		if item.LocationID != id {
			continue
		}
		if !sameDay(item.Timestamp, date) {
			continue
		}
		if !found || item.Timestamp.After(latest) {
			latest = item.Timestamp
			found = true
		}
	}
	if !found {
		return true, time.Time{}, nil
	}
	// «Нужно обновить», если последняя запись старше TTL (например, 1 час).
	// В in-memory — просто возвращаем false (запись есть — не трогаем).
	// Если нужна логика TTL — уточните и добавьте.
	return false, latest, nil
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}
