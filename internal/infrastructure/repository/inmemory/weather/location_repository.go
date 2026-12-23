package weather

import (
	"context"
	"fmt"
	"math"
	"sync"

	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	loc "github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/location"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/weather/repository"
)

// cellSize — тот же snap, что и в postgres-репо (если у вас другое значение — подставьте).
// В postgres-репозитории это, скорее всего, 0.1° или 0.5° — уточните и синхронизируйте.
const cellSize = 0.1

type locationRepository struct {
	mu   sync.RWMutex
	byID map[vo.ID]*loc.Location
	// ключ — "lat_snap:lon_snap"
	byKey map[string]*loc.Location
}

func NewLocationRepository() domain.LocationRepository {
	return &locationRepository{
		byID:  make(map[vo.ID]*loc.Location),
		byKey: make(map[string]*loc.Location),
	}
}

func (r *locationRepository) FindOrCreateCell(ctx context.Context, lat, lon float64) (*loc.Location, error) {
	key := cellKey(lat, lon)

	r.mu.Lock()
	defer r.mu.Unlock()

	if existing, ok := r.byKey[key]; ok {
		return existing, nil
	}

	l, err := loc.New(lat, lon)
	if err != nil {
		return nil, err
	}

	r.byID[l.ID] = l
	r.byKey[key] = l
	return l, nil
}

func (r *locationRepository) FindAll(ctx context.Context) ([]*loc.Location, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*loc.Location, 0, len(r.byID))
	for _, l := range r.byID {
		out = append(out, l)
	}
	return out, nil
}

func (r *locationRepository) GetByID(ctx context.Context, id vo.ID) (*loc.Location, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	l, ok := r.byID[id]
	if !ok {
		return nil, loc.ErrLocationNotFound // TODO: уточнить имя ошибки
	}
	return l, nil
}

// cellKey — snap координат к сетке cellSize, чтобы совпадать с postgres-логикой.
func cellKey(lat, lon float64) string {
	snapLat := math.Floor(lat/cellSize) * cellSize
	snapLon := math.Floor(lon/cellSize) * cellSize
	return fmt.Sprintf("%.4f:%.4f", snapLat, snapLon)
}
