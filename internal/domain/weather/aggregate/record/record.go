package record

import (
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

// Record — запись погоды, привязанная к ячейке (Location).
// Без FarmID: ячейка глобальная, «ферма» — у организации.
type Record struct {
	ev.BaseAggregate
	ID         vo.ID
	LocationID vo.ID
	Kind       Kind
	Source     Source
	Timestamp  time.Time  // время наблюдения / прогноза
	ForecastAt *time.Time // когда был сделан прогноз (для FORECAST)
	Data       WeatherData
	DailyData  *DailyWeatherData
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func NewCurrent(locationID vo.ID, source Source, data WeatherData) *Record {
	return newRecord(locationID, KindCurrent, source, time.Now(), nil, data)
}

func NewForecast(locationID vo.ID, source Source, forecastFor time.Time, data WeatherData) *Record {
	now := time.Now()
	return newRecord(locationID, KindForecast, source, forecastFor, &now, data)
}

func NewForecastDaily(locationID vo.ID, source Source, observedAt time.Time, data DailyWeatherData) *Record {
	r := newRecord(locationID, KindForecast, source, observedAt, nil, WeatherData{})
	r.DailyData = &data
	return r
}

func NewHistorical(locationID vo.ID, source Source, observedAt time.Time, data WeatherData) *Record {
	return newRecord(locationID, KindHistorical, source, observedAt, nil, data)
}
func NewHistoricalDaily(locationID vo.ID, source Source, observedAt time.Time, data DailyWeatherData) *Record {
	r := newRecord(locationID, KindHistorical, source, observedAt, nil, WeatherData{})
	r.DailyData = &data
	return r
}
func newRecord(locationID vo.ID, kind Kind, source Source, ts time.Time, forecastAt *time.Time, data WeatherData) *Record {
	now := time.Now()
	r := &Record{
		ID:         vo.NewID(),
		LocationID: locationID,
		Kind:       kind,
		Source:     source,
		Timestamp:  ts,
		ForecastAt: forecastAt,
		Data:       data,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	//r.AddEvent(NewRecordCreated(r.ID, kind))
	return r
}
