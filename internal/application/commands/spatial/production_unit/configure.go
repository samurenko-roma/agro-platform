package productionunit

import (
	"context"

	command "github.com/samurenkoroma/agro-platform/internal/application/commands"
	service "github.com/samurenkoroma/agro-platform/internal/application/services/spatial"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	pu "github.com/samurenkoroma/agro-platform/internal/domain/spatial/aggregate/production_unit"
	repo "github.com/samurenkoroma/agro-platform/internal/domain/spatial/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

// Configure production unit
// @Summary Сгенерировать схему узла
// @Tags spatial
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ConfigureCommand true "ID родителя и схема раскладки"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Failure 400 {object} response.ErrResponse "VALIDATION_ERROR"
// @Router /api/commands/spatial.configure_production_unit [post]
func (h *Handler) Configure(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*ConfigureCommand)
	if !ok {
		return nil, command.ErrInvalidCommandType
	}

	orgId, ok := ctxkeys.FromContext(ctx, ctxkeys.OrganizationID)
	if !ok {
		return nil, command.ErrMissingOrganizationID
	}

	return h.uow.Execute(ctx, providers.NewSpatialProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		spatialProvider, ok := provider.(repo.SpatialProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}

		parent, err := spatialProvider.Units().GetByID(ctx, cmd.Id, vo.ID(orgId))
		if err != nil {
			return nil, err
		}
		if parent == nil {
			return nil, ErrProductionUnitNotFound
		}
		if parent.ArchivedAt != nil {
			return nil, pu.ErrParentArchived
		}

		generator := service.NewUnitLayoutGenerator(
			spatialProvider.Units(),
			exec,
			h.topology,
		)

		created, err := generator.Generate(ctx, parent, cmd.Schema)
		if err != nil {
			return nil, err
		}

		// AreaCalculator — отдельным шагом, после создания.
		// Generate не считает площадь (политика уровня сервиса).
		for _, unit := range created {
			area, ok, err := h.areaCalc.Calculate(ctx, unit)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
			unit.SetArea(area)
			if err := spatialProvider.Units().Save(ctx, unit); err != nil {
				return nil, err
			}
			// unit уже зарегистрирован в exec внутри Generate — повторная
			// регистрация не нужна (Publish вызовется один раз на агрегат).
		}

		return response.Id(parent.ID), nil
	})
}
