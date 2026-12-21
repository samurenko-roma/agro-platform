package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	rec "github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/record"
	"github.com/samurenkoroma/agro-platform/internal/domain/weather/repository"
)

type recordRepository struct {
	db uow.DB
}

func NewRecordRepository(db uow.DB) repository.RecordRepository {
	return &recordRepository{db: db}
}

func (r *recordRepository) Save(ctx context.Context, record *rec.Record) error {
	dataJSON, err := json.Marshal(record.Data)
	if err != nil {
		return fmt.Errorf("marshal weather data: %w", err)
	}

	const q = `
		INSERT INTO weather.records (
			id, location_id, source, kind, recorded_at, forecast_at, data, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		)
		ON CONFLICT (id) DO UPDATE SET
			data       = EXCLUDED.data,
			forecast_at = EXCLUDED.forecast_at,
			updated_at = now()
	`
	_, err = r.db.Exec(ctx, q,
		record.ID, record.LocationID, string(record.Source), string(record.Kind),
		record.Timestamp, record.ForecastAt, dataJSON, record.CreatedAt, record.UpdatedAt,
	)
	return err
}

func (r *recordRepository) SaveBatch(ctx context.Context, records []*rec.Record) error {
	if len(records) == 0 {
		return nil
	}
	const q = `
		INSERT INTO weather.records (
			id, location_id, source, kind, recorded_at, forecast_at, data, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		)
		ON CONFLICT (location_id, source, kind, recorded_at) DO UPDATE SET
			data       = EXCLUDED.data,
			forecast_at = EXCLUDED.forecast_at,
			updated_at = now()
	`

	for _, record := range records {
		var dataJSON []byte
		var err error
		if record.Kind == rec.KindHistorical {
			dataJSON, err = json.Marshal(record.DailyData)
		} else {
			dataJSON, err = json.Marshal(record.Data)

		}
		if err != nil {
			return fmt.Errorf("marshal weather data: %w", err)
		}
		if _, err := r.db.Exec(ctx, q,
			record.ID, record.LocationID, string(record.Source), string(record.Kind),
			record.Timestamp, record.ForecastAt, dataJSON, record.CreatedAt, record.UpdatedAt,
		); err != nil {
			return err
		}
	}
	return nil
}

// NeedUpdate — проверяет, нужно ли обновить историю для локации.
// Возвращает:
//   - need=true, если записей нет или последняя запись раньше date;
//   - last — время последней записи (zero, если записей нет);
//   - err — ошибка БД.
func (r *recordRepository) NeedUpdate(ctx context.Context, locationID vo.ID, date time.Time) (bool, time.Time, error) {
	const q = `
		SELECT recorded_at
		FROM weather.records
		WHERE location_id = $1
		  AND kind = 'HISTORICAL'
		ORDER BY recorded_at DESC
		LIMIT 1
	`

	var last time.Time
	err := r.db.QueryRow(ctx, q, locationID).Scan(&last)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, time.Time{}, nil // записей нет — нужно обновить
	}
	if err != nil {
		return false, time.Time{}, err
	}
	return last.Before(date), last, nil
}

func (r *recordRepository) GetLatestCurrent(ctx context.Context, locationID vo.ID) (*rec.Record, error) {
	const q = `
		SELECT id, location_id, source, kind, recorded_at, forecast_at, data, created_at, updated_at
		FROM weather.records
		WHERE location_id = $1 AND kind = 'CURRENT'
		ORDER BY recorded_at DESC
		LIMIT 1
	`
	record, err := scanRecord(r.db.QueryRow(ctx, q, locationID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return record, nil
}

func (r *recordRepository) ListForecast(ctx context.Context, locationID vo.ID, from time.Time) ([]*rec.Record, error) {
	const q = `
		SELECT id, location_id, source, kind, recorded_at, forecast_at, data, created_at, updated_at
		FROM weather.records
		WHERE location_id = $1 AND kind = 'FORECAST' AND recorded_at >= $2
		ORDER BY recorded_at
	`
	return r.scanMany(ctx, q, locationID, from.Format(time.DateOnly))
}

func (r *recordRepository) ListHistorical(ctx context.Context, filter repository.RecordFilter) ([]*rec.Record, error) {
	q := `
		SELECT id, location_id, source, kind, recorded_at, forecast_at, data, created_at, updated_at
		FROM weather.records
		WHERE 1=1
	`
	args := []any{}
	idx := 1
	if filter.LocationID != nil {
		q += " AND location_id = $" + itoa(idx)
		args = append(args, *filter.LocationID)
		idx++
	}
	if filter.Kind != nil {
		q += " AND kind = $" + itoa(idx)
		args = append(args, string(*filter.Kind))
		idx++
	}
	if filter.From != nil {
		q += " AND recorded_at >= $" + itoa(idx)
		args = append(args, *filter.From)
		idx++
	}
	if filter.To != nil {
		q += " AND recorded_at <= $" + itoa(idx)
		args = append(args, *filter.To)
		idx++
	}
	q += " ORDER BY recorded_at"
	if filter.Limit > 0 {
		q += " LIMIT $" + itoa(idx)
		args = append(args, filter.Limit)
		idx++
		_ = idx
	}
	return r.scanMany(ctx, q, args...)
}

func (r *recordRepository) scanMany(ctx context.Context, q string, args ...any) ([]*rec.Record, error) {
	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*rec.Record, 0)
	for rows.Next() {
		record, err := scanRecord(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, record)
	}
	return out, rows.Err()
}

func scanRecord(row interface{ Scan(...any) error }) (*rec.Record, error) {
	var (
		record    rec.Record
		sourceStr string
		kindStr   string
		dataJSON  []byte
	)
	if err := row.Scan(
		&record.ID, &record.LocationID, &sourceStr, &kindStr,
		&record.Timestamp, &record.ForecastAt, &dataJSON,
		&record.CreatedAt, &record.UpdatedAt,
	); err != nil {
		return nil, err
	}
	record.Source = rec.Source(sourceStr)
	record.Kind = rec.Kind(kindStr)
	if err := json.Unmarshal(dataJSON, &record.Data); err != nil {
		return nil, fmt.Errorf("unmarshal weather data: %w", err)
	}
	if err := json.Unmarshal(dataJSON, &record.DailyData); err != nil {
		return nil, fmt.Errorf("unmarshal weather data: %w", err)
	}
	return &record, nil
}

func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}
