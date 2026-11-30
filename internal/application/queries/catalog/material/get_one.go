package material

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type getOneHandler struct{ items Projection }

type GetOneQuery struct {
	ID vo.ID `json:"id" validate:"required"`
}

func NewGetOne(items Projection) queries.Handler { return &getOneHandler{items: items} }

// Ask
// @Summary Получить материал каталога
// @Tags catalog
// @Router /api/queries/catalog.material.get_one [post]
func (h *getOneHandler) Ask(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*GetOneQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	return h.items.Get(ctx, q.ID, orgID)
}
