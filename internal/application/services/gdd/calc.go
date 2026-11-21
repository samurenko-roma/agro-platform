package gdd

import (
	"context"
	"fmt"
	"sort"
	"time"

	item "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
	variant "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_variant"
	rec "github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/record"
)

func baseTemperatureFromItem(it *item.CultivatedItem) (float64, error) {
	if it.GrowingProfile == nil {
		return 0, fmt.Errorf("gdd: item %s has no growing profile", it.ID)
	}
	ap, ok := it.GrowingProfile.(item.AgronomyProfile)
	if !ok {
		return 0, fmt.Errorf("gdd: item %s is not a plant (kind=%s)", it.ID, it.Kind)
	}
	return ap.ThermalRequirements.BaseTemperature, nil
}

func targetGDDFromVariant(v *variant.CultivatedVariant) *float64 {
	if v.VariantProfile == nil {
		return nil
	}
	vp, ok := v.VariantProfile.(variant.VarietyProfile)
	if !ok {
		return nil
	}
	if vp.Maturity == nil || vp.Maturity.GDDToHarvest == nil {
		return nil
	}
	return vp.Maturity.GDDToHarvest
}

// accumulateGDD — суммирует GDD по дням.
// records — почасовые (Open-Meteo), группируем по дате, считаем T_avg, GDD_day.
func accumulateGDD(records []*rec.Record, baseTemp float64) (acc float64, days int) {
	dayTemps := map[string][]float64{}
	for _, r := range records {
		if r.Data.Temperature == nil {
			continue
		}
		day := r.Timestamp.Format("2006-01-02")
		dayTemps[day] = append(dayTemps[day], *r.Data.Temperature)
	}
	for _, temps := range dayTemps {
		if len(temps) == 0 {
			continue
		}
		var sum float64
		for _, t := range temps {
			sum += t
		}
		avg := sum / float64(len(temps))
		gdd := avg - baseTemp
		if gdd > 0 {
			acc += gdd
		}
		days++
	}
	return acc, days
}

// predictHarvest — по прогнозу определяет дату, когда накопленный GDD
// достигнет targetGDD. Использует weather.GetForecast (не provider напрямую).
func (s *Service) predictHarvest(ctx context.Context, lat, lon float64, currentGDD, targetGDD, baseTemp float64) (*time.Time, error) {
	records, err := s.weather.GetForecast(ctx, lat, lon, 16)
	if err != nil {
		return nil, err
	}
	dayTemps := map[string][]float64{}
	for _, r := range records {
		if r.Data.Temperature == nil {
			continue
		}
		day := r.Timestamp.Format("2006-01-02")
		dayTemps[day] = append(dayTemps[day], *r.Data.Temperature)
	}
	days := make([]string, 0, len(dayTemps))
	for d := range dayTemps {
		days = append(days, d)
	}
	sort.Strings(days)

	acc := currentGDD
	for _, d := range days {
		temps := dayTemps[d]
		var sum float64
		for _, t := range temps {
			sum += t
		}
		avg := sum / float64(len(temps))
		gdd := avg - baseTemp
		if gdd > 0 {
			acc += gdd
		}
		if acc >= targetGDD {
			t, _ := time.Parse("2006-01-02", d)
			return &t, nil
		}
	}
	return nil, nil // не достигли за 16 дней
}
