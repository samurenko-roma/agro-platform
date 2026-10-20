package repository

import (
	"context"

	cropprotocol "github.com/samurenkoroma/agro-platform/internal/domain/farming/aggregate/crop_protocol"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type CropProtocolRepository interface {
	Save(ctx context.Context, root *cropprotocol.CropProtocol) error
	GetByID(ctx context.Context, id vo.ID) (*cropprotocol.CropProtocol, error)
	GetByItem(ctx context.Context, itemID vo.ID) ([]*cropprotocol.CropProtocol, error)
	GetDefault(ctx context.Context, itemID vo.ID) (*cropprotocol.CropProtocol, error)
	Exists(ctx context.Context, id vo.ID) (bool, error)
	Archive(ctx context.Context, id vo.ID) error
}
