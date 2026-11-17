package batch

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type listHandler struct{ batches Projection }

type ListQuery struct {
	ProductionUnitID *vo.ID  `json:"productionUnitId,omitempty"`
	CultivatedItemID *vo.ID  `json:"cultivatedItemId,omitempty"`
	Status           *string `json:"status,omitempty"`
	Archived         *bool   `json:"archived,omitempty"`
}

func NewList(batches Projection) queries.Handler {
	return &listHandler{batches: batches}
}

// Ask
// @Summary Список посевов
// @Tags cultivation
// @Router /api/queries/cultivation.batch.get_list [post]
func (h *listHandler) Ask(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*ListQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	return h.batches.List(ctx, orgID, ListFilter{
		ProductionUnitID: q.ProductionUnitID,
		CultivatedItemID: q.CultivatedItemID,
		Status:           q.Status,
		Archived:         q.Archived,
	})
}
