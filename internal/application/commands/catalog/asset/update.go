package asset

import (
	"context"
	"time"

	command "github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	catalog "github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

// Update
// @Summary Обновить материал каталога
// @Tags catalog
// @Router /api/commands/catalog.asset.update [post]
func (h *Handler) Update(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*UpdateCommand)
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
		if a.ArchivedAt != nil {
			return nil, ErrAssetArchived
		}
		if cmd.Name != nil {
			if *cmd.Name == "" {
				return nil, ErrNameRequired
			}
			a.Name = *cmd.Name
		}
		if cmd.Brand != nil {
			a.Brand = cmd.Brand
		}
		if cmd.Category != nil {
			a.Category = cmd.Category
		}
		if len(cmd.Profile) > 0 {
			profile, err := decodeProfile(a.Type, cmd.Profile)
			if err != nil {
				return nil, err
			}
			if err := a.SetProfile(profile); err != nil {
				return nil, err
			}
		}
		a.UpdatedAt = time.Now()
		if err := cp.Assets().Save(ctx, a); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(a)
		return response.Id(a.ID), nil
	})
}
