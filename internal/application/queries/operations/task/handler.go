package task

import (
	"context"
	"time"

	"github.com/samurenkoroma/agro-platform/internal/application/queries"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

type Handler struct {
	tasks Projection
}

func NewHandler(tasks Projection) *Handler {
	return &Handler{tasks: tasks}
}

type ListQuery struct {
	BatchID          *vo.ID     `json:"batchId,omitempty"`
	ProductionUnitID *vo.ID     `json:"productionUnitId,omitempty"`
	Status           *string    `json:"status,omitempty"`
	AssignedTo       *vo.ID     `json:"assignedTo,omitempty"`
	DueBefore        *time.Time `json:"dueBefore,omitempty"`
	IncludeArchived  bool       `json:"includeArchived,omitempty"`
}

// GetList
// @Summary Список задач
// @Tags operations
// @Security BearerAuth
// @Param request body ListQuery true "Фильтр"
// @Success 200 {object} response.SuccessResponse{data=[]ListItem}
// @Router /api/queries/operations.task.list [post]
func (h *Handler) GetList(ctx context.Context, payload any) (any, error) {
	q, ok := payload.(*ListQuery)
	if !ok {
		return nil, queries.ErrInvalidQueryType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	return h.tasks.List(ctx, orgID, ListFilter{
		BatchID:          q.BatchID,
		ProductionUnitID: q.ProductionUnitID,
		Status:           q.Status,
		AssignedTo:       q.AssignedTo,
		DueBefore:        q.DueBefore,
		IncludeArchived:  q.IncludeArchived,
	})
}
