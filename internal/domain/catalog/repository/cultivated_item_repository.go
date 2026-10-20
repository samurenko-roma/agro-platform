package repository

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type CultivatedItemRepository interface {
	Save(ctx context.Context, entity *cultivateditem.CultivatedItem) error
	GetByID(ctx context.Context, id vo.ID) (*cultivateditem.CultivatedItem, error)
	GetByKind(ctx context.Context, kind cultivateditem.Kind) ([]*cultivateditem.CultivatedItem, error)
	GetAll(ctx context.Context) ([]*cultivateditem.CultivatedItem, error)
	Exists(ctx context.Context, name string) (bool, error)
	Archive(ctx context.Context, id vo.ID) error
}
