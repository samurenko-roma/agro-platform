package batch

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	gdd "github.com/samurenkoroma/agro-platform/internal/application/services/gdd"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type Handler struct {
	svc     *gdd.Service
	batches Projection
}

func NewHandler(batches Projection, svc *gdd.Service) Handler {
	return Handler{svc: svc, batches: batches}
}

type GDDQuery struct {
	BatchID vo.ID `json:"batchId" validate:"required"`
}

// GetGDD
// @Summary GDD для посева
// @Tags cultivation
// @Router /api/queries/cultivation.batch.gdd [post]
func (h *Handler) GetGDD(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*GDDQuery)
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

type OneQuery struct {
	ID vo.ID `json:"id" validate:"required"`
}

// GetOne
// @Summary Получить посев
// @Tags cultivation
// @Router /api/queries/cultivation.batch.one [post]
func (h *Handler) GetOne(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*OneQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	return h.batches.Get(ctx, q.ID, orgID)
}

type ListQuery struct {
	ProductionUnitID *vo.ID  `json:"productionUnitId,omitempty"`
	CultivatedItemID *vo.ID  `json:"cultivatedItemId,omitempty"`
	Status           *string `json:"status,omitempty"`
	Archived         *bool   `json:"archived,omitempty"`
}

// GetList
// @Summary Список посевов
// @Tags cultivation
// @Router /api/queries/cultivation.batch.list [post]
func (h *Handler) GetList(ctx context.Context, payload any) (any, error) {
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
