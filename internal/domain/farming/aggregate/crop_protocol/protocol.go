package cropprotocol

import (
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type CropProtocol struct {
	ev.BaseAggregate
	ID               vo.ID
	CultivatedItemID vo.ID
	Name             string
	Description      *string
	StageProfiles    []StageProfile
	IsDefault        bool // ← новое: протокол по умолчанию
	Metadata         vo.Metadata
	CreatedAt        time.Time
	UpdatedAt        time.Time
	ArchivedAt       *time.Time
}
