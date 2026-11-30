package cultivatedvariant

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	catalog "github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type ArchiveCommand struct {
	ID vo.ID `json:"id" validate:"required"`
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
