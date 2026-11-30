package cultivateditem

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
