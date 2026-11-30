package repository

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/material"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type MaterialRepository interface {
	Save(ctx context.Context, m *material.CatalogMaterial) error
	GetByID(ctx context.Context, id, ownerID vo.ID) (*material.CatalogMaterial, error)
	List(ctx context.Context, filter MaterialFilter) ([]*material.CatalogMaterial, error)
	Archive(ctx context.Context, id vo.ID) error
}

type MaterialFilter struct {
	OwnerID  vo.ID
	Type     *material.Type
	Search   *string
	Archived *bool
}
