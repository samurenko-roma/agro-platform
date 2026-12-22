package catalog

import (
	"context"
	"strings"
	"sync"

	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/material"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type materialRepository struct {
	mu   sync.RWMutex
	byID map[vo.ID]*material.CatalogMaterial
}

func NewMaterialRepository() domain.MaterialRepository {
	return &materialRepository{byID: make(map[vo.ID]*material.CatalogMaterial)}
}

func (r *materialRepository) Save(ctx context.Context, m *material.CatalogMaterial) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[m.ID] = m
	return nil
}

func (r *materialRepository) GetByID(ctx context.Context, id, ownerID vo.ID) (*material.CatalogMaterial, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.byID[id]
	if !ok {
		return nil, ErrMaterialNotFound
	}
	if m.OwnerID != ownerID {
		return nil, ErrMaterialNotFound
	}
	return m, nil
}

func (r *materialRepository) List(ctx context.Context, filter domain.MaterialFilter) ([]*material.CatalogMaterial, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]*material.CatalogMaterial, 0, len(r.byID))
	for _, m := range r.byID {
		if !filter.OwnerID.IsZero() && m.OwnerID != filter.OwnerID {
			continue
		}
		if filter.Type != nil && m.Type != *filter.Type {
			continue
		}
		if filter.Search != nil && *filter.Search != "" &&
			!strings.Contains(strings.ToLower(m.Name), strings.ToLower(*filter.Search)) {
			continue
		}
		if filter.Archived != nil {
			isArchived := m.ArchivedAt != nil
			if isArchived != *filter.Archived {
				continue
			}
		}
		out = append(out, m)
	}
	return out, nil
}

func (r *materialRepository) Snapshot() []*material.CatalogMaterial {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*material.CatalogMaterial, 0, len(r.byID))
	for _, m := range r.byID {
		out = append(out, m)
	}
	return out
}
