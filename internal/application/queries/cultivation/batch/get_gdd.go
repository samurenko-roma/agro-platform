package batch

import (
	"context"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	gdd "github.com/samurenkoroma/agro-platform/internal/application/services/gdd"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type getGDDHandler struct{ svc *gdd.Service }

type GetGDDQuery struct {
	BatchID vo.ID `json:"batchId" validate:"required"`
}

func NewGetGDD(svc *gdd.Service) queries.Handler {
	return &getGDDHandler{svc: svc}
}

// Ask
// @Summary GDD для посева
// @Tags cultivation
// @Router /api/queries/cultivation.batch.get_gdd [post]
func (h *getGDDHandler) Ask(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*GetGDDQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	res, err := h.svc.Calculate(ctx, q.BatchID, orgID, 45.92, 30.01)
	if err != nil {
		return nil, err
	}
	return res, nil
}

type GDDDetail struct {
	AccumulatedGDD    float64    `json:"accumulatedGdd"`
	TargetGDD         *float64   `json:"targetGdd,omitempty"`
	BaseTemperature   float64    `json:"baseTemperature"`
	ExpectedHarvestAt *time.Time `json:"expectedHarvestAt,omitempty"`
	DaysElapsed       int        `json:"daysElapsed"`
}
