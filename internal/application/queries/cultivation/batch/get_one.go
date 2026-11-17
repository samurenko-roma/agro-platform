package batch

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type getOneHandler struct{ batches Projection }

type GetOneQuery struct {
	ID vo.ID `json:"id" validate:"required"`
}

func NewGetOne(batches Projection) queries.Handler {
	return &getOneHandler{batches: batches}
}

// Ask
// @Summary Получить посев
// @Tags cultivation
// @Router /api/queries/cultivation.batch.get_one [post]
func (h *getOneHandler) Ask(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*GetOneQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	return h.batches.Get(ctx, q.ID, orgID)
}
