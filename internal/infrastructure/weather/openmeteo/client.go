package openmeteo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Granularity string

const (
	forecastBaseURL               = "https://api.open-meteo.com/v1/forecast"
	historicalBaseURL             = "https://archive-api.open-meteo.com/v1/archive"
	GranularityHourly Granularity = "hourly"
	GranularityDaily  Granularity = "daily"
)

var hourlyVars = []string{
	"temperature_2m",
	"relative_humidity_2m",
	"dew_point_2m",
	"apparent_temperature",
	"precipitation_probability",
	"precipitation",
	"rain",
	"snowfall",
	"weather_code",
	"cloud_cover",
	"surface_pressure",
	"wind_speed_10m",
	"wind_direction_10m",
	"wind_gusts_10m",
	"shortwave_radiation",
	"uv_index",
	"sunshine_duration",
	"soil_temperature_0cm",
	"soil_temperature_6cm",
	"soil_moisture_0_to_1cm",
	"soil_moisture_1_to_3cm",
	"et0_fao_evapotranspiration",
	"vapour_pressure_deficit",
	"visibility",
	"is_day",
}
var dailyVars = []string{
	"weather_code",
	"temperature_2m_max",
	"temperature_2m_min",
	"temperature_2m_mean",
	"precipitation_sum",
	"rain_sum",
	"snowfall_sum",
	"precipitation_hours",
	"wind_speed_10m_max",
	"wind_gusts_10m_max",
	"wind_direction_10m_dominant",
	"shortwave_radiation_sum",
	"et0_fao_evapotranspiration",
	"sunrise",
	"sunset",
	"sunshine_duration",
	"daylight_duration",
	"winddirection_10m_dominant",
	"soil_temperature_0_to_7cm_mean",
	"soil_temperature_7_to_28cm_mean",
}

var currentVars = []string{
	"temperature_2m",
	"relative_humidity_2m",
	"apparent_temperature",
	"precipitation",
	"rain",
	"weather_code",
	"cloud_cover",
	"surface_pressure",
	"wind_speed_10m",
	"wind_direction_10m",
	"wind_gusts_10m",
	"is_day",
}

type client struct {
	http    *http.Client
	timeout time.Duration
}

func newClient() *client {
	return &client{
		http:    &http.Client{Timeout: 20 * time.Second},
		timeout: 20 * time.Second,
	}
}

// response — ответ Open-Meteo (current + hourly).
type response struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`

	Current struct {
		Time                string   `json:"time"`
		Temperature2m       *float64 `json:"temperature_2m"`
		RelativeHumidity2m  *float64 `json:"relative_humidity_2m"`
		ApparentTemperature *float64 `json:"apparent_temperature"`
		Precipitation       *float64 `json:"precipitation"`
		Rain                *float64 `json:"rain"`
		WeatherCode         *int     `json:"weather_code"`
		CloudCover          *float64 `json:"cloud_cover"`
		SurfacePressure     *float64 `json:"surface_pressure"`
		WindSpeed10m        *float64 `json:"wind_speed_10m"`
		WindDirection10m    *float64 `json:"wind_direction_10m"`
		WindGusts10m        *float64 `json:"wind_gusts_10m"`
		IsDay               *int     `json:"is_day"`
	} `json:"current"`

	Hourly struct {
		Time                     []string   `json:"time"`
		Temperature2m            []*float64 `json:"temperature_2m"`
		RelativeHumidity2m       []*float64 `json:"relative_humidity_2m"`
		DewPoint2m               []*float64 `json:"dew_point_2m"`
		ApparentTemperature      []*float64 `json:"apparent_temperature"`
		PrecipitationProbability []*float64 `json:"precipitation_probability"`
		Precipitation            []*float64 `json:"precipitation"`
		Rain                     []*float64 `json:"rain"`
		Snowfall                 []*float64 `json:"snowfall"`
		WeatherCode              []*int     `json:"weather_code"`
		CloudCover               []*float64 `json:"cloud_cover"`
		SurfacePressure          []*float64 `json:"surface_pressure"`
		WindSpeed10m             []*float64 `json:"wind_speed_10m"`
		WindDirection10m         []*float64 `json:"wind_direction_10m"`
		WindGusts10m             []*float64 `json:"wind_gusts_10m"`
		ShortwaveRadiation       []*float64 `json:"shortwave_radiation"`
		UVIndex                  []*float64 `json:"uv_index"`
		SunshineDuration         []*float64 `json:"sunshine_duration"`
		SoilTemperature0cm       []*float64 `json:"soil_temperature_0cm"`
		SoilTemperature6cm       []*float64 `json:"soil_temperature_6cm"`
		SoilMoisture0to1cm       []*float64 `json:"soil_moisture_0_to_1cm"`
		SoilMoisture1to3cm       []*float64 `json:"soil_moisture_1_to_3cm"`
		ET0FaoEvapotranspiration []*float64 `json:"et0_fao_evapotranspiration"`
		VapourPressureDeficit    []*float64 `json:"vapour_pressure_deficit"`
		Visibility               []*float64 `json:"visibility"`
		IsDay                    []*int     `json:"is_day"`
	} `json:"hourly"`

	Daily struct {
		Time                     []string   `json:"time"`
		Temperature2mMax         []*float64 `json:"temperature_2m_max"`
		Temperature2mMin         []*float64 `json:"temperature_2m_min"`
		Temperature2mMean        []*float64 `json:"temperature_2m_mean"`
		PrecipitationSum         []*float64 `json:"precipitation_sum"`
		RainSum                  []*float64 `json:"rain_sum"`
		SnowfallSum              []*float64 `json:"snowfall_sum"`
		PrecipitationHours       []*float64 `json:"precipitation_hours"`
		SunshineDuration         []*float64 `json:"sunshine_duration"`
		DaylightDuration         []*float64 `json:"daylight_duration"`
		WindSpeed10mMax          []*float64 `json:"wind_speed_10m_max"`
		WindGusts10mMax          []*float64 `json:"wind_gusts_10m_max"`
		WindDirection10mDominant []*float64 `json:"wind_direction_10m_dominant"`
		ShortwaveRadiationSum    []*float64 `json:"shortwave_radiation_sum"`
		ET0FaoEvapotranspiration []*float64 `json:"et0_fao_evapotranspiration"`
		SoilTemperature7Mean     []*float64 `json:"soil_temperature_0_to_7cm_mean"`
		SoilTemperatureTo28Mean  []*float64 `json:"soil_temperature_7_to_28cm_mean"`
		Sunrise                  []string   `json:"sunrise"`
		Sunset                   []string   `json:"sunset"`
		WeatherCode              []*int     `json:"weather_code"`
	} `json:"daily"`
}

func (c *client) fetch(ctx context.Context, baseURL string, params url.Values) (*response, error) {
	const maxRetries = 3

	reqURL := fmt.Sprintf("%s?%s", baseURL, params.Encode())

	for attempt := 0; attempt <= maxRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
		if err != nil {
			return nil, fmt.Errorf("open-meteo: build request: %w", err)
		}

		resp, err := c.http.Do(req)
		if err != nil {
			return nil, fmt.Errorf("open-meteo: do request: %w", err)
		}

		// Успех — декодируем и возвращаем.
		if resp.StatusCode == http.StatusOK {
			var out response
			err := json.NewDecoder(resp.Body).Decode(&out)
			_ = resp.Body.Close()
			if err != nil {
				return nil, fmt.Errorf("open-meteo: decode: %w", err)
			}
			return &out, nil
		}

		// 429 / 5xx — retry.
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			body, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()

			if attempt == maxRetries {
				return nil, fmt.Errorf("open-meteo: status %d after %d retries: %s",
					resp.StatusCode, maxRetries, string(body))
			}

			wait := 60 * time.Second
			if ra := resp.Header.Get("Retry-After"); ra != "" {
				if secs, err := strconv.Atoi(ra); err == nil && secs > 0 {
					wait = time.Duration(secs) * time.Second
				}
			}

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(wait):
			}
			continue
		}

		// Остальные ошибки — сразу.
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		return nil, fmt.Errorf("open-meteo: status %d: %s", resp.StatusCode, string(body))
	}

	return nil, fmt.Errorf("open-meteo: max retries reached")
}

func (c *client) fetchCurrent(ctx context.Context, lat, lon float64) (*response, error) {
	params := url.Values{}
	params.Set("latitude", fmt.Sprintf("%.4f", lat))
	params.Set("longitude", fmt.Sprintf("%.4f", lon))
	params.Set("current", strings.Join(currentVars, ","))
	params.Set("wind_speed_unit", "kmh")
	params.Set("timezone", "auto")
	return c.fetch(ctx, forecastBaseURL, params)
}

func (c *client) fetchForecast(ctx context.Context, lat, lon float64, days int, g Granularity) (*response, error) {
	if days < 1 || days > 16 {
		days = 7
	}

	params := url.Values{}
	params.Set("latitude", fmt.Sprintf("%.4f", lat))
	params.Set("longitude", fmt.Sprintf("%.4f", lon))
	params.Set(string(g), strings.Join(getVars(g), ","))
	params.Set("forecast_days", fmt.Sprintf("%d", days))
	params.Set("wind_speed_unit", "kmh")
	params.Set("timezone", "auto")
	return c.fetch(ctx, forecastBaseURL, params)
}

func (c *client) fetchHistorical(ctx context.Context, lat, lon float64, from, to time.Time) (*response, error) {
	params := url.Values{}
	params.Set("latitude", fmt.Sprintf("%.4f", lat))
	params.Set("longitude", fmt.Sprintf("%.4f", lon))
	//params.Set("hourly", strings.Join(hourlyVars, ","))
	params.Set("daily", strings.Join(dailyVars, ","))
	params.Set("start_date", from.Format("2006-01-02"))
	params.Set("end_date", to.Format("2006-01-02"))
	params.Set("wind_speed_unit", "kmh")
	params.Set("timezone", "Europe/Kiev")
	return c.fetch(ctx, historicalBaseURL, params)
}

func getVars(g Granularity) []string {
	switch g {
	case GranularityHourly:
		return hourlyVars
	case GranularityDaily:
		return dailyVars
	default:
		return []string{}
	}
}
