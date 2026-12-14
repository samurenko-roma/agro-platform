package weather

import (
	"time"

	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	rec "github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/record"
)

type Detail struct {
	ID         vo.ID                 `json:"id"`
	LocationID vo.ID                 `json:"locationId"`
	Kind       string                `json:"kind"`
	Source     string                `json:"source"`
	Timestamp  time.Time             `json:"timestamp"`
	ForecastAt *time.Time            `json:"forecastAt,omitempty"`
	Data       rec.WeatherData       `json:"data"`
	Daily      *rec.DailyWeatherData `json:"daily,omitempty"`
}

func toDetail(r *rec.Record) *Detail {
	if r == nil {
		return nil
	}
	return &Detail{
		ID:         r.ID,
		LocationID: r.LocationID,
		Kind:       string(r.Kind),
		Source:     string(r.Source),
		Timestamp:  r.Timestamp,
		ForecastAt: r.ForecastAt,
		Data:       r.Data,
		Daily:      r.DailyData,
	}
}

func toDetailList(records []*rec.Record) []*Detail {
	out := make([]*Detail, 0, len(records))
	for _, r := range records {
		out = append(out, toDetail(r))
	}
	return out
}
