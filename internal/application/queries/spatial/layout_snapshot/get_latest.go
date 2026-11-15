package layoutsnapshot

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type getLatestHandler struct{ proj Projection }

func NewGetLatest(proj Projection) queries.Handler { return &getLatestHandler{proj: proj} }

type GetLatestQuery struct{}

func (h *getLatestHandler) Ask(ctx context.Context, payload any) (any, error) {
	if _, ok := payload.(*GetLatestQuery); !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	return h.proj.GetLatest(ctx, orgID)
}
