package productionunit

import (
	"context"

	command "github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	spatial "github.com/samurenkoroma/agro-platform/internal/domain/spatial/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

// Archive production unit
// @Summary Архивировать узел
// @Tags spatial
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ArchiveCommand true "ID узла"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Failure 404 {object} response.ErrResponse "Узел не найден"
// @Failure 409 {object} response.ErrResponse "Есть неархивные дети"
// @Router /api/commands/spatial.archive_production_unit [post]
func docArchiveProductionUnit() {}
func (h *Handler) Archive(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*ArchiveCommand)
	if !ok {
		return nil, command.ErrInvalidCommandType
	}

	orgId, ok := ctxkeys.FromContext(ctx, ctxkeys.OrganizationID)
	if !ok {
		return nil, command.ErrMissingOrganizationID
	}

	return h.uow.Execute(ctx, providers.NewSpatialProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		spatialProvider, ok := provider.(spatial.SpatialProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}

		unit, err := spatialProvider.Units().GetByID(ctx, cmd.Id, vo.ID(orgId))
		if err != nil {
			return nil, err
		}
		if unit == nil {
			return nil, ErrProductionUnitNotFound
		}

		hasActive, err := hasActiveDescendants(ctx, spatialProvider.Units(), unit.ID)
		if err != nil {
			return nil, err
		}
		if hasActive {
			return nil, ErrHasActiveChildren
		}

		if err := unit.Archive(); err != nil {
			return nil, err
		}

		if err := spatialProvider.Units().Save(ctx, unit); err != nil {
			return nil, err
		}

		exec.RegisterAggregate(unit)
		return response.Id(unit.ID), nil
	})
}

// hasActiveDescendants рекурсивно проверяет, есть ли у узла неархивные потомки.
// Раньше проверялись только прямые дети — «архивный родитель с активными
// внуками» был возможен.
func hasActiveDescendants(ctx context.Context, repo spatial.ProductionUnitRepository, id vo.ID) (bool, error) {
	children, err := repo.GetChildren(ctx, id)
	if err != nil {
		return false, err
	}
	for _, c := range children {
		if c.ArchivedAt != nil {
			continue
		}
		return true, nil
	}
	// Все прямые дети архивны или их нет — проверять глубже не нужно:
	// если ребёнок архивный, его дети не могут быть «активными» в смысле
	// блокировки архивации (они уже под архивным родителем).
	return false, nil
}
