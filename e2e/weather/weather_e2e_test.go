//go:build integration

package weather_test

import (
	"net/http"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/testutil/e2e"
)

func newWeatherClient(t *testing.T) *e2e.Client {
	t.Helper()
	c := e2e.NewClient(t, "all")
	c.SetupOrg(t, "weather@example.com", "weather", "secret123", "Weather-ферма")
	return c
}

func TestE2E_Weather_Current_MissingCoords(t *testing.T) {
	c := newWeatherClient(t)
	env := c.Query("weather.current", map[string]any{})
	if env.Success {
		t.Fatal("expected validation error for missing latitude/longitude")
	}
}

func TestE2E_Weather_Current_Unauthorized(t *testing.T) {
	c := e2e.NewClient(t, "weather", "iam")
	status, env := c.PostWithoutAuth("/api/queries/weather.current", map[string]any{
		"latitude": 45.9, "longitude": 30.5,
	})
	if status != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", status)
	}
	if env.Success {
		t.Error("expected success=false")
	}
}

func TestE2E_Weather_Forecast_MissingCoords(t *testing.T) {
	c := newWeatherClient(t)
	env := c.Query("weather.forecast", map[string]any{})
	if env.Success {
		t.Fatal("expected validation error")
	}
}

func TestE2E_Weather_Historical_MissingCoords(t *testing.T) {
	c := newWeatherClient(t)
	env := c.Query("weather.historical", map[string]any{})
	if env.Success {
		t.Fatal("expected validation error")
	}
}

// Позитивный weather.current — реальный внешний вызов. Пропускаем до решения о моке.
func TestE2E_Weather_Current_Success(t *testing.T) {
	t.Skip("requires external weather API; enable after mocking or in staging")
}
