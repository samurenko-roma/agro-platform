package cultivateditem

import (
	"context"
	"encoding/json"

	"github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	catalog "github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type UpdateProfileCommand struct {
	ID             vo.ID           `json:"id" validate:"required"`
	GrowingProfile json.RawMessage `json:"growingProfile" validate:"required"`
}

// UpdateProfile
// @Summary Обновить профиль
// @Description Обновить Профиль
// @Tags catalog
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body UpdateProfileCommand true "id, growingProfile"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Failure 400 {object} response.ErrResponse "VALIDATION_ERROR"
// @Router /api/commands/catalog.cultivated.update_item_profile [post]
func (h *Handler) UpdateProfile(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*UpdateProfileCommand)
	if !ok {
		return nil, commands.ErrInvalidCommandType
	}

	return h.uow.Execute(ctx, providers.NewCatalogProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		catalogProvider, ok := provider.(catalog.CatalogProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}

		item, err := catalogProvider.CultivatedItems().GetByID(ctx, cmd.ID)
		if err != nil {
			return nil, err
		}

		profile, err := decodeGrowingProfile(item.Kind, cmd.GrowingProfile)
		if err != nil {
			return nil, err
		}

		if err := item.SetGrowingProfile(profile); err != nil { // ← Set, не Change
			return nil, err
		}

		if err := catalogProvider.CultivatedItems().Save(ctx, item); err != nil {
			return nil, err
		}

		exec.RegisterAggregate(item)
		return response.Id(item.ID), nil
	})
}
