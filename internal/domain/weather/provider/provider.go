package provider

import (
	"context"
	"time"

	rec "github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/record"
)

// WeatherProvider — порт для любого источника погодных данных.
// Принимает координаты (lat, lon), не зависит от домена Location.
// Open-Meteo, станция, датчик — все реализуют этот интерфейс.
type WeatherProvider interface {
	// Name — идентификатор провайдера (для логов и Source в Record).
	Name() rec.Source

	// FetchCurrent — текущая погода в точке.
	FetchCurrent(ctx context.Context, lat, lon float64) (*rec.WeatherData, error)

	// FetchForecast — почасовой прогноз на days дней вперёд.
	FetchForecast(ctx context.Context, lat, lon float64, days int) ([]ForecastPoint, error)

	// FetchHistorical — исторические данные за период.
	FetchHistorical(ctx context.Context, lat, lon float64, from, to time.Time) ([]HistoricalPoint, error)
}

type ForecastPoint struct {
	Time      time.Time
	Data      rec.WeatherData
	DailyData rec.DailyWeatherData
}

type HistoricalPoint struct {
	Time time.Time
	Data rec.DailyWeatherData
}
