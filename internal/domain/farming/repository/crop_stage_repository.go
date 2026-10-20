package repository

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/domain/farming/aggregate/crop_stage"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type CropStageRepository interface {
	Save(ctx context.Context, root *cropstage.CropStage) error
	GetByID(ctx context.Context, id vo.ID) (*cropstage.CropStage, error)
	GetByItem(ctx context.Context, cropID vo.ID) ([]*cropstage.CropStage, error)
	Exists(ctx context.Context, id vo.ID) (bool, error)
}
