package catalog

import (
	"context"
	"strings"
	"sync"

	cv "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_variant"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type cultivatedVariantRepository struct {
	mu   sync.RWMutex
	byID map[vo.ID]*cv.CultivatedVariant
}

func NewCultivatedVariantRepository() domain.CultivatedVariantRepository {
	return &cultivatedVariantRepository{byID: make(map[vo.ID]*cv.CultivatedVariant)}
}

func (r *cultivatedVariantRepository) Save(ctx context.Context, v *cv.CultivatedVariant) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[v.ID] = v
	return nil
}

func (r *cultivatedVariantRepository) GetByID(ctx context.Context, id vo.ID) (*cv.CultivatedVariant, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.byID[id]
	if !ok {
		return nil, ErrCultivatedVariantNotFound
	}
	return v, nil
}

func (r *cultivatedVariantRepository) GetByItem(ctx context.Context, itemID vo.ID) ([]*cv.CultivatedVariant, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*cv.CultivatedVariant, 0)
	for _, v := range r.byID {
		if v.CultivatedItemID == itemID {
			out = append(out, v)
		}
	}
	return out, nil
}

func (r *cultivatedVariantRepository) GetByType(ctx context.Context, variantType cv.VariantType) ([]*cv.CultivatedVariant, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*cv.CultivatedVariant, 0)
	for _, v := range r.byID {
		if v.VariantType == variantType {
			out = append(out, v)
		}
	}
	return out, nil
}

func (r *cultivatedVariantRepository) Exists(ctx context.Context, name string, itemID vo.ID) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, v := range r.byID {
		if v.CultivatedItemID == itemID && strings.EqualFold(v.Name, name) {
			return true, nil
		}
	}
	return false, nil
}

func (r *cultivatedVariantRepository) Snapshot() []*cv.CultivatedVariant {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*cv.CultivatedVariant, 0, len(r.byID))
	for _, v := range r.byID {
		out = append(out, v)
	}
	return out
}
