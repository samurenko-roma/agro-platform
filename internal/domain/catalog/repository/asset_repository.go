package repository

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/asset"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type AssetRepository interface {
	Save(ctx context.Context, a *asset.CatalogAsset) error
	GetByID(ctx context.Context, id, ownerID vo.ID) (*asset.CatalogAsset, error)
	List(ctx context.Context, filter AssetFilter) ([]*asset.CatalogAsset, error)
	Archive(ctx context.Context, id vo.ID) error
}

type AssetFilter struct {
	OwnerID  vo.ID
	Type     *asset.Type
	Search   *string
	Archived *bool
}
