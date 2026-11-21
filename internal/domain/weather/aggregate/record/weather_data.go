package record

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
