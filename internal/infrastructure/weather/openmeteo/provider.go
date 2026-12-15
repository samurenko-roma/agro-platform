package openmeteo

import (
	"context"
	"fmt"
	"time"

	rec "github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/record"
	provider "github.com/samurenkoroma/agro-platform/internal/domain/weather/provider"
)

type Provider struct {
	client *client
}

func NewProvider() *Provider {

	return &Provider{client: newClient()}
}

func (p *Provider) Name() rec.Source {
	return rec.SourceOpenMeteo
}

func (p *Provider) FetchCurrent(ctx context.Context, lat, lon float64) (*rec.WeatherData, error) {
	resp, err := p.client.fetchCurrent(ctx, lat, lon)
	if err != nil {
		return nil, fmt.Errorf("open-meteo FetchCurrent: %w", err)
	}
	cur := resp.Current
	data := &rec.WeatherData{
		Temperature:          cur.Temperature2m,
		TemperatureFeelsLike: cur.ApparentTemperature,
		Humidity:             cur.RelativeHumidity2m,
		Precipitation:        cur.Precipitation,
		Rain:                 cur.Rain,
		WeatherCode:          cur.WeatherCode,
		CloudCover:           cur.CloudCover,
		PressureSea:          cur.SurfacePressure,
		WindSpeed:            cur.WindSpeed10m,
		WindDirection:        cur.WindDirection10m,
		WindGusts:            cur.WindGusts10m,
	}
	if cur.IsDay != nil {
		isDay := *cur.IsDay == 1
		data.IsDay = &isDay
	}
	return data, nil
}

func (p *Provider) FetchForecast(ctx context.Context, lat, lon float64, days int) ([]provider.ForecastPoint, error) {
	resp, err := p.client.fetchForecast(ctx, lat, lon, days, GranularityDaily)
	if err != nil {
		return nil, fmt.Errorf("open-meteo FetchForecast: %w", err)
	}

	loc, err := time.LoadLocation(resp.Timezone)
	if err != nil {
		loc = time.UTC
	}

	points := make([]provider.ForecastPoint, 0, len(resp.Daily.Time))
	for i, timeStr := range resp.Daily.Time {
		t, err := time.ParseInLocation("2006-01-02", timeStr, time.Local)
		if err != nil {
			continue
		}
		points = append(points, provider.ForecastPoint{
			Time:      t,
			DailyData: mapDailyIndex(resp, i, loc),
		})
	}
	return points, nil
}

func (p *Provider) FetchHistorical(ctx context.Context, lat, lon float64, from, to time.Time) ([]provider.HistoricalPoint, error) {
	resp, err := p.client.fetchHistorical(ctx, lat, lon, from, to)
	if err != nil {
		return nil, fmt.Errorf("open-meteo FetchHistorical: %w", err)
	}

	loc, err := time.LoadLocation(resp.Timezone)
	if err != nil {
		loc = time.UTC
	}

	points := make([]provider.HistoricalPoint, 0, len(resp.Daily.Time))
	for i, timeStr := range resp.Daily.Time {
		t, err := time.ParseInLocation("2006-01-02", timeStr, time.Local)
		if err != nil {
			continue
		}
		points = append(points, provider.HistoricalPoint{
			Time: t,
			Data: mapDailyIndex(resp, i, loc),
		})
	}
	return points, nil
}

// mapDailyIndex — маппинг одного дня из Open-Meteo в DailyWeatherData.
func mapDailyIndex(resp *response, i int, loc *time.Location) rec.DailyWeatherData {
	d := resp.Daily
	res := rec.DailyWeatherData{}

	if i < len(d.WeatherCode) {
		res.WeatherCode = d.WeatherCode[i]
	}

	if i < len(d.SoilTemperature7Mean) {
		res.SoilTemperatureTo7Mean = d.SoilTemperature7Mean[i]
	}
	if i < len(d.SoilTemperatureTo28Mean) {
		res.SoilTemperatureTo28Mean = d.SoilTemperatureTo28Mean[i]
	}

	if i < len(d.Sunrise) && d.Sunrise[i] != "" {
		if t, err := time.ParseInLocation("2006-01-02T15:04", d.Sunrise[i], loc); err == nil {
			res.Sunrise = &t
		}
	}
	if i < len(d.Sunset) && d.Sunset[i] != "" {
		if t, err := time.ParseInLocation("2006-01-02T15:04", d.Sunset[i], loc); err == nil {
			res.Sunset = &t
		}
	}

	if i < len(d.Temperature2mMax) {
		res.TemperatureMax = d.Temperature2mMax[i]
	}
	if i < len(d.Temperature2mMin) {
		res.TemperatureMin = d.Temperature2mMin[i]
	}
	if i < len(d.Temperature2mMean) {
		res.TemperatureMean = d.Temperature2mMean[i]
	}
	if i < len(d.PrecipitationSum) {
		res.PrecipitationSum = d.PrecipitationSum[i]
	}
	if i < len(d.RainSum) {
		res.RainSum = d.RainSum[i]
	}
	if i < len(d.SnowfallSum) {
		res.SnowfallSum = d.SnowfallSum[i]
	}
	if i < len(d.PrecipitationHours) {
		res.PrecipitationHours = d.PrecipitationHours[i]
	}
	if i < len(d.SunshineDuration) {
		res.SunshineDuration = d.SunshineDuration[i]
	}
	if i < len(d.DaylightDuration) {
		res.DaylightDuration = d.DaylightDuration[i]
	}
	if i < len(d.WindSpeed10mMax) {
		res.WindSpeed10mMax = d.WindSpeed10mMax[i]
	}
	if i < len(d.WindGusts10mMax) {
		res.WindGusts10mMax = d.WindGusts10mMax[i]
	}
	if i < len(d.WindDirection10mDominant) {
		res.WindDirection10mDominant = d.WindDirection10mDominant[i]
	}
	if i < len(d.ShortwaveRadiationSum) {
		res.ShortwaveRadiationSum = d.ShortwaveRadiationSum[i]
	}
	if i < len(d.ET0FaoEvapotranspiration) {
		res.ET0FaoEvapotranspiration = d.ET0FaoEvapotranspiration[i]
	}
	return res
}

//// mapHourlyIndex — маппинг одного часа из Open-Meteo в WeatherData.
//func mapHourlyIndex(resp *response, i int) rec.WeatherData {
//	h := resp.Hourly
//	d := rec.WeatherData{}
//	if i < len(h.Temperature2m) {
//		d.Temperature = h.Temperature2m[i]
//	}
//	if i < len(h.RelativeHumidity2m) {
//		d.Humidity = h.RelativeHumidity2m[i]
//	}
//	if i < len(h.DewPoint2m) {
//		d.DewPoint = h.DewPoint2m[i]
//	}
//	if i < len(h.ApparentTemperature) {
//		d.TemperatureFeelsLike = h.ApparentTemperature[i]
//	}
//	if i < len(h.PrecipitationProbability) {
//		d.PrecipitationProb = h.PrecipitationProbability[i]
//	}
//	if i < len(h.Precipitation) {
//		d.Precipitation = h.Precipitation[i]
//	}
//	if i < len(h.Rain) {
//		d.Rain = h.Rain[i]
//	}
//	if i < len(h.Snowfall) {
//		d.Snowfall = h.Snowfall[i]
//	}
//	if i < len(h.WeatherCode) {
//		d.WeatherCode = h.WeatherCode[i]
//	}
//	if i < len(h.CloudCover) {
//		d.CloudCover = h.CloudCover[i]
//	}
//	if i < len(h.SurfacePressure) {
//		d.PressureSea = h.SurfacePressure[i]
//	}
//	if i < len(h.WindSpeed10m) {
//		d.WindSpeed = h.WindSpeed10m[i]
//	}
//	if i < len(h.WindDirection10m) {
//		d.WindDirection = h.WindDirection10m[i]
//	}
//	if i < len(h.WindGusts10m) {
//		d.WindGusts = h.WindGusts10m[i]
//	}
//	if i < len(h.ShortwaveRadiation) {
//		d.SolarRadiation = h.ShortwaveRadiation[i]
//	}
//	if i < len(h.UVIndex) {
//		d.UVIndex = h.UVIndex[i]
//	}
//	if i < len(h.SunshineDuration) {
//		d.SunshineDuration = h.SunshineDuration[i]
//	}
//	if i < len(h.SoilTemperature0cm) {
//		d.SoilTemperature0cm = h.SoilTemperature0cm[i]
//	}
//	if i < len(h.SoilTemperature6cm) {
//		d.SoilTemperature6cm = h.SoilTemperature6cm[i]
//	}
//	if i < len(h.SoilMoisture0to1cm) {
//		d.SoilMoisture0_1cm = h.SoilMoisture0to1cm[i]
//	}
//	if i < len(h.SoilMoisture1to3cm) {
//		d.SoilMoisture1_3cm = h.SoilMoisture1to3cm[i]
//	}
//	if i < len(h.ET0FaoEvapotranspiration) {
//		d.Evapotranspiration = h.ET0FaoEvapotranspiration[i]
//	}
//	if i < len(h.VapourPressureDeficit) {
//		d.VapourPressureDef = h.VapourPressureDeficit[i]
//	}
//	if i < len(h.Visibility) {
//		d.Visibility = h.Visibility[i]
//	}
//	if i < len(h.IsDay) {
//		if h.IsDay[i] != nil {
//			isDay := *h.IsDay[i] == 1
//			d.IsDay = &isDay
//		}
//	}
//	return d
//}
