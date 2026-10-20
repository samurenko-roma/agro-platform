package catalog

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type cultivatedItemRepository struct {
	items map[vo.ID]*cultivateditem.CultivatedItem
}

func (c cultivatedItemRepository) Save(ctx context.Context, entity *cultivateditem.CultivatedItem) error {
	//TODO implement me
	panic("implement me")
}

func (c cultivatedItemRepository) GetByID(ctx context.Context, id vo.ID) (*cultivateditem.CultivatedItem, error) {
	//TODO implement me
	panic("implement me")
}

func (c cultivatedItemRepository) GetByKind(ctx context.Context, kind cultivateditem.Kind) ([]*cultivateditem.CultivatedItem, error) {
	//TODO implement me
	panic("implement me")
}

func (c cultivatedItemRepository) GetAll(ctx context.Context) ([]*cultivateditem.CultivatedItem, error) {
	//TODO implement me
	panic("implement me")
}

func (c cultivatedItemRepository) Exists(ctx context.Context, name string) (bool, error) {
	//TODO implement me
	panic("implement me")
}

func (c cultivatedItemRepository) Archive(ctx context.Context, id vo.ID) error {
	//TODO implement me
	panic("implement me")
}

func NewCultivatedItemRepository() repository.CultivatedItemRepository {
	return &cultivatedItemRepository{items: make(map[vo.ID]*cultivateditem.CultivatedItem)}
}
