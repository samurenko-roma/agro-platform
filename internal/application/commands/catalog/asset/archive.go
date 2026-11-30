package asset

import (
	"context"

	command "github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	catalog "github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

// Archive
// @Summary Архивировать материал
// @Tags catalog
// @Router /api/commands/catalog.asset.archive [post]
func (h *Handler) Archive(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*ArchiveCommand)
	if !ok {
		return nil, command.ErrInvalidCommandType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	return h.uow.Execute(ctx, providers.NewCatalogProvider, func(p repository.RepositoryProvider, exec uow.Execution) (any, error) {
		cp, ok := p.(catalog.CatalogProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}
		a, err := cp.Assets().GetByID(ctx, cmd.ID, orgID)
		if err != nil {
			return nil, err
		}
		if a == nil {
			return nil, ErrAssetNotFound
		}
		if err := a.Archive(); err != nil {
			return nil, err
		}
		if err := cp.Assets().Save(ctx, a); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(a)
		return response.Id(a.ID), nil
	})
}
