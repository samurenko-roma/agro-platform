package record

import "time"

// WeatherData — набор метеопоказателей в одной записи.
// Все поля опциональны: разные источники дают разный набор данных.
type WeatherData struct {
	Temperature          *float64 `json:"temperature,omitempty"`          // °C
	TemperatureFeelsLike *float64 `json:"temperatureFeelsLike,omitempty"` // °C
	Humidity             *float64 `json:"humidity,omitempty"`             // %
	DewPoint             *float64 `json:"dewPoint,omitempty"`             // °C

	Precipitation     *float64 `json:"precipitation,omitempty"`     // мм
	PrecipitationProb *float64 `json:"precipitationProb,omitempty"` // % (только для прогноза)
	Rain              *float64 `json:"rain,omitempty"`              // мм
	Snowfall          *float64 `json:"snowfall,omitempty"`          // см

	WindSpeed     *float64 `json:"windSpeed,omitempty"`     // км/ч
	WindDirection *float64 `json:"windDirection,omitempty"` // градусы
	WindGusts     *float64 `json:"windGusts,omitempty"`     // км/ч

	PressureSea *float64 `json:"pressureSea,omitempty"` // гПа
	CloudCover  *float64 `json:"cloudCover,omitempty"`  // %

	SolarRadiation   *float64 `json:"solarRadiation,omitempty"` // Вт/м²
	UVIndex          *float64 `json:"uvIndex,omitempty"`
	SunshineDuration *float64 `json:"sunshineDuration,omitempty"` // секунды

	SoilTemperature0cm *float64 `json:"soilTemperature0cm,omitempty"` // °C
	SoilTemperature6cm *float64 `json:"soilTemperature6cm,omitempty"` // °C
	SoilMoisture0_1cm  *float64 `json:"soilMoisture0_1cm,omitempty"`  // м³/м³
	SoilMoisture1_3cm  *float64 `json:"soilMoisture1_3cm,omitempty"`  // м³/м³

	Evapotranspiration *float64 `json:"evapotranspiration,omitempty"` // мм
	VapourPressureDef  *float64 `json:"vapourPressureDef,omitempty"`  // кПа (VPD)

	WeatherCode *int     `json:"weatherCode,omitempty"` // WMO code
	Visibility  *float64 `json:"visibility,omitempty"`  // м
	IsDay       *bool    `json:"isDay,omitempty"`
}

type DailyWeatherData struct {
	WeatherCode     *int     `json:"weatherCode,omitempty"` // WMO code
	TemperatureMax  *float64 `json:"temperatureMax,omitempty"`
	TemperatureMin  *float64 `json:"temperatureMin,omitempty"`
	TemperatureMean *float64 `json:"temperatureMean,omitempty"`

	SoilTemperatureTo7Mean  *float64 `json:"soilTemperatureTo7Mean,omitempty"`
	SoilTemperatureTo28Mean *float64 `json:"soilTemperatureTo28Mean,omitempty"`

	PrecipitationSum   *float64 `json:"precipitationSum,omitempty"`
	RainSum            *float64 `json:"rainSum,omitempty"`
	SnowfallSum        *float64 `json:"snowfallSum,omitempty"`
	PrecipitationHours *float64 `json:"precipitationHours,omitempty"`

	Sunrise                  *time.Time `json:"sunrise,omitempty"`
	Sunset                   *time.Time `json:"sunset,omitempty"`
	SunshineDuration         *float64   `json:"sunshineDuration,omitempty"`
	DaylightDuration         *float64   `json:"daylightDuration,omitempty"`
	WindSpeed10mMax          *float64   `json:"windSpeed10mMax,omitempty"`
	WindGusts10mMax          *float64   `json:"windGusts10mMax,omitempty"`
	WindDirection10mDominant *float64   `json:"windDirection10mDominant,omitempty"`
	ShortwaveRadiationSum    *float64   `json:"shortwaveRadiationSum,omitempty"`
	ET0FaoEvapotranspiration *float64   `json:"et0FaoEvapotranspiration,omitempty"`
}
