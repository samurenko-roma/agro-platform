package layoutsnapshot

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type getLatestHandler struct{ proj Projection }

func NewGetLatest(proj Projection) queries.Handler { return &getLatestHandler{proj: proj} }

type GetLatestQuery struct{}

func (h *getLatestHandler) Ask(ctx context.Context, payload any) (any, error) {
	if _, ok := payload.(*GetLatestQuery); !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, ok := ctxkeys.FromContext(ctx, ctxkeys.OrganizationID)
	if !ok {
		return nil, queries.ErrMissingOrganizationID
	}
	return h.proj.GetLatest(ctx, vo.ID(orgID))
}
