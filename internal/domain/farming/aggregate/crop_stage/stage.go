package cropstage

import (
	"time"

	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type CropStage struct {
	ID               vo.ID
	CultivatedItemID vo.ID
	Code             string
	Name             string
	Order            int
	BBCH             *string
	DurationDays     *int
	ExpectedGDD      *float64
	Metadata         vo.Metadata
	CreatedAt        time.Time
	UpdatedAt        time.Time
	ArchivedAt       *time.Time
}
