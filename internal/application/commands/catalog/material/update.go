package material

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
// @Router /api/commands/catalog.material.update [post]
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
		m, err := cp.Materials().GetByID(ctx, cmd.ID, orgID)
		if err != nil {
			return nil, err
		}
		if m == nil {
			return nil, ErrMaterialNotFound
		}
		if m.ArchivedAt != nil {
			return nil, ErrMaterialArchived
		}
		if cmd.Name != nil {
			if *cmd.Name == "" {
				return nil, ErrNameRequired
			}
			m.Name = *cmd.Name
		}
		if cmd.Brand != nil {
			m.Brand = cmd.Brand
		}
		if cmd.Category != nil {
			m.Category = cmd.Category
		}
		if len(cmd.Profile) > 0 {
			profile, err := decodeProfile(m.Type, cmd.Profile)
			if err != nil {
				return nil, err
			}
			if err := m.SetProfile(profile); err != nil {
				return nil, err
			}
		}
		m.UpdatedAt = time.Now()
		if err := cp.Materials().Save(ctx, m); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(m)
		return response.Id(m.ID), nil
	})
}
