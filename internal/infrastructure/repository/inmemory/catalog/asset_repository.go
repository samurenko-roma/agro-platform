package catalog

import (
	"context"
	"strings"
	"sync"

	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/asset"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type assetRepository struct {
	mu   sync.RWMutex
	byID map[vo.ID]*asset.CatalogAsset
}

func NewAssetRepository() domain.AssetRepository {
	return &assetRepository{byID: make(map[vo.ID]*asset.CatalogAsset)}
}

func (r *assetRepository) Save(ctx context.Context, a *asset.CatalogAsset) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[a.ID] = a
	return nil
}

func (r *assetRepository) GetByID(ctx context.Context, id, ownerID vo.ID) (*asset.CatalogAsset, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.byID[id]
	if !ok {
		return nil, ErrAssetNotFound
	}
	if a.OwnerID != ownerID {
		return nil, ErrAssetNotFound
	}
	return a, nil
}

func (r *assetRepository) List(ctx context.Context, filter domain.AssetFilter) ([]*asset.CatalogAsset, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]*asset.CatalogAsset, 0, len(r.byID))
	for _, a := range r.byID {
		// OwnerID — всегда задан (обязательная изоляция).
		if !filter.OwnerID.IsZero() && a.OwnerID != filter.OwnerID {
			continue
		}
		// Type — указатель: если задан, фильтруем.
		if filter.Type != nil && a.Type != *filter.Type {
			continue
		}
		// Search — указатель: регистронезависимый поиск по Name.
		if filter.Search != nil && *filter.Search != "" &&
			!strings.Contains(strings.ToLower(a.Name), strings.ToLower(*filter.Search)) {
			continue
		}
		// Archived — указатель: true → только архивные, false → только активные.
		if filter.Archived != nil {
			isArchived := a.ArchivedAt != nil
			if isArchived != *filter.Archived {
				continue
			}
		}
		out = append(out, a)
	}
	return out, nil
}

// Snapshot — только для тестов (не входит в интерфейс).
func (r *assetRepository) Snapshot() []*asset.CatalogAsset {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*asset.CatalogAsset, 0, len(r.byID))
	for _, a := range r.byID {
		out = append(out, a)
	}
	return out
}
