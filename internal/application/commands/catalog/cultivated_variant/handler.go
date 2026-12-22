package cultivatedvariant

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	cultivatedvariant "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_variant"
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
// @Summary Создать сорт/породу/штамм
// @Description Создать CultivatedVariant — подсущность культуры
// @Tags catalog
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateVariantCommand true "ID культуры, имя, variantType, variantProfile"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Failure 400 {object} response.ErrResponse "VALIDATION_ERROR"
// @Failure 409 {object} response.ErrResponse "уже существует"
// @Router /api/commands/catalog.cultivated.create_variant [post]
func (h *Handler) Create(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*CreateVariantCommand)
	if !ok {
		return nil, commands.ErrInvalidCommandType
	}

	variantType := cultivatedvariant.VariantType(cmd.VariantType)
	if !variantType.IsValid() {
		return nil, cultivatedvariant.ErrInvalidVariantType
	}

	var profile cultivatedvariant.VariantProfile
	if len(cmd.VariantProfile) > 0 && string(cmd.VariantProfile) != "null" {
		// Теперь присваиваем результат
		var err error
		profile, err = variantType.DecodeProfile(cmd.VariantProfile)
		if err != nil {
			return nil, err
		}
	}

	return h.uow.Execute(ctx, providers.NewCatalogProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		catalogProvider, ok := provider.(catalog.CatalogProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}

		item, err := catalogProvider.CultivatedItems().GetByID(ctx, cmd.CultivatedItemID)
		if err != nil {
			return nil, err
		}

		// Кросс-агрегатная проверка: variantType совместим с kind родителя
		if !isVariantTypeCompatible(item.Kind, variantType) {
			return nil, cultivatedvariant.ErrIncompatibleVariant
		}

		exist, err := catalogProvider.CultivatedVariants().Exists(ctx, cmd.Name, cmd.CultivatedItemID)
		if err != nil {
			return nil, err
		}
		if exist {
			return nil, ErrVariantAlreadyExists
		}

		root, err := cultivatedvariant.New(cmd.CultivatedItemID, variantType, cmd.Name)
		if err != nil {
			return nil, err
		}
		root.Breeder = cmd.Breeder

		if profile != nil {
			if err := root.SetVariantProfile(profile); err != nil {
				return nil, err
			}
		}

		if err := catalogProvider.CultivatedVariants().Save(ctx, root); err != nil {
			return nil, err
		}

		exec.RegisterAggregate(root)
		return response.Id(root.ID), nil
	})
}

// Archive
// @Summary Архивировать вариант
// @Tags catalog
// @Router /api/commands/catalog.cultivated.archive_variant [post]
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

		variant, err := catalogProvider.CultivatedVariants().GetByID(ctx, cmd.ID)
		if err != nil {
			return nil, err
		}

		if err := variant.Archive(); err != nil {
			return nil, err
		}

		if err := catalogProvider.CultivatedVariants().Save(ctx, variant); err != nil {
			return nil, err
		}

		exec.RegisterAggregate(variant)
		return nil, nil
	})
}
