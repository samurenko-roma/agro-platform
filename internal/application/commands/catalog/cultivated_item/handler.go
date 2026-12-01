package cultivateditem

import (
	"context"
	"fmt"

	"github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	cultivateditem "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
	catalog "github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type Handler struct {
	uow uow.UnitOfWork
}

func NewHandler(uow uow.UnitOfWork) *Handler {
	return &Handler{uow: uow}
}

// Create
// @Summary Создать культуру/гриб/животное
// @Description Создать CultivatedItem — справочную сущность (растение, гриб, животное)
// @Tags catalog
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateItemCommand true "Название, kind, категория, growingProfile"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Failure 400 {object} response.ErrResponse "VALIDATION_ERROR"
// @Failure 409 {object} response.ErrResponse "уже существует"
// @Router /api/commands/catalog.cultivated.create_item [post]
func (h *Handler) Create(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*CreateItemCommand)
	if !ok {
		return nil, commands.ErrInvalidCommandType
	}

	kind := cultivateditem.Kind(cmd.Kind)
	if !kind.IsValid() {
		return nil, ErrInvalidKind
	}
	category := cultivateditem.Category(cmd.Category)

	var profile cultivateditem.GrowingProfile
	if len(cmd.GrowingProfile) > 0 && string(cmd.GrowingProfile) != "null" {

		p, err := decodeGrowingProfile(kind, cmd.GrowingProfile)
		fmt.Printf("request: %s / profile: %s", cmd.GrowingProfile, p)
		if err != nil {
			return nil, err
		}
		profile = p
	}

	return h.uow.Execute(ctx, providers.NewCatalogProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		catalogProvider, ok := provider.(catalog.CatalogProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}

		exist, err := catalogProvider.CultivatedItems().Exists(ctx, cmd.Name)
		if err != nil {
			return nil, err
		}
		if exist {
			return nil, ErrItemAlreadyExists
		}

		root, err := cultivateditem.New(cmd.Name, kind, category, cmd.Family)
		if err != nil {
			return nil, err
		}
		root.LatinName = cmd.LatinName

		if profile != nil {
			if err := root.SetGrowingProfile(profile); err != nil {
				return nil, err
			}
		}

		if cmd.Description != nil {
			root.Description = *cmd.Description
		}

		if err := catalogProvider.CultivatedItems().Save(ctx, root); err != nil {
			return nil, err
		}

		exec.RegisterAggregate(root)

		return response.Id(root.ID), nil
	})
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

// Archive
// @Summary Архивировать
// @Tags catalog
// @Router /api/commands/catalog.cultivated.archive_item [post]
func (h *Handler) Archive(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*ArchiveCommand)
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

		if err := item.Archive(); err != nil {
			return nil, err
		}

		if err := catalogProvider.CultivatedItems().Save(ctx, item); err != nil {
			return nil, err
		}

		exec.RegisterAggregate(item)
		return nil, nil
	})
}
