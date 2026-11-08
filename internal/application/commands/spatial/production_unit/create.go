package productionunit

import (
	"context"

	command "github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	pu "github.com/samurenkoroma/agro-platform/internal/domain/spatial/aggregate/production_unit"
	spatial "github.com/samurenkoroma/agro-platform/internal/domain/spatial/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

// Create production unit
// @Summary Создать узел
// @Tags spatial
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateCommand true "Параметры узла"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Failure 400 {object} response.ErrResponse "VALIDATION_ERROR"
// @Router /api/commands/spatial.create_production_unit [post]
func (h *Handler) Create(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*CreateCommand)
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

		var parentCode string

		if cmd.ParentID != nil {
			parent, err := spatialProvider.Units().GetByID(ctx, *cmd.ParentID, vo.ID(orgId))
			if err != nil {
				return nil, err
			}
			if parent == nil {
				return nil, pu.ErrParentNotFound
			}
			if parent.ArchivedAt != nil {
				return nil, pu.ErrParentArchived
			}
			if !h.topology.CanAttach(parent.Type, cmd.Type) {
				return nil, pu.ErrInvalidHierarchy
			}
			parentCode = parent.Code
		}

		seq, err := spatialProvider.Units().GetNextSequence(ctx, vo.ID(orgId), cmd.ParentID, cmd.Type)
		if err != nil {
			return nil, err
		}

		code := pu.BuildCode(parentCode, cmd.Type, seq)

		unit := pu.New(vo.ID(orgId), cmd.ParentID, cmd.Type, code, &cmd.Name, seq)
		unit.Properties.AddCapabilities(cmd.Capabilities)

		if cmd.Position != nil {
			unit.Properties.Position = cmd.Position
		}
		if cmd.Dimensions != nil {
			unit.AddDimensions(cmd.Dimensions)
		}
		if cmd.Geometry != nil {
			if err := unit.SetGeometry(*cmd.Geometry); err != nil {
				return nil, err
			}
		}

		// Площадь: приоритет — ручной override, иначе — AreaCalculator.
		if cmd.Area != nil {
			m2, err := cmd.Area.Unit.ToSquareMeters(cmd.Area.Value)
			if err != nil {
				return nil, err
			}
			unit.SetArea(m2)
		} else if area, ok, err := h.areaCalc.Calculate(ctx, unit); err != nil {
			return nil, err
		} else if ok {
			unit.SetArea(area)
		}

		if err := spatialProvider.Units().Save(ctx, unit); err != nil {
			return nil, err
		}

		if len(cmd.Children) > 0 {
			// Счётчики seq по типу — разные типы детей имеют независимые счётчики.
			nextSeq := make(map[pu.ProductionUnitType]int)
			for i := range cmd.Children {
				child := &cmd.Children[i]

				if child.Type == "" {
					return nil, pu.ErrInvalidHierarchy
				}
				if !h.topology.CanAttach(unit.Type, child.Type) {
					return nil, pu.ErrInvalidHierarchy
				}

				seq, ok := nextSeq[child.Type]
				if !ok {
					s, err := spatialProvider.Units().GetNextSequence(ctx, vo.ID(orgId), &unit.ID, child.Type)
					if err != nil {
						return nil, err
					}
					seq = s
				}

				code := pu.BuildCode(unit.Code, child.Type, seq)
				ch := pu.New(vo.ID(orgId), &unit.ID, child.Type, code, &child.Name, seq)

				if child.Position != nil {
					ch.Properties.Position = child.Position
				}
				if child.Dimensions != nil {
					ch.AddDimensions(child.Dimensions)
				}
				if child.Geometry != nil {
					if err := ch.SetGeometry(*child.Geometry); err != nil {
						return nil, err
					}
				}

				if child.Area != nil {
					m2, err := child.Area.Unit.ToSquareMeters(child.Area.Value)
					if err != nil {
						return nil, err
					}
					ch.SetArea(m2)
				} else if area, ok, err := h.areaCalc.Calculate(ctx, ch); err != nil {
					return nil, err
				} else if ok {
					ch.SetArea(area)
				}

				if err := spatialProvider.Units().Save(ctx, ch); err != nil {
					return nil, err
				}
				nextSeq[child.Type] = seq + 1
			}
		}

		exec.RegisterAggregate(unit)
		return response.Id(unit.ID), nil
	})
}
