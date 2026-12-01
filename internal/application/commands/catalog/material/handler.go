package material

import (
	"context"
	"time"

	command "github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/material"
	catalog "github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type Handler struct{ uow uow.UnitOfWork }

func NewHandler(uow uow.UnitOfWork) *Handler { return &Handler{uow: uow} }

// Create
// @Summary Создать материал каталога
// @Tags catalog
// @Router /api/commands/catalog.material.create [post]
func (h *Handler) Create(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*CreateCommand)
	if !ok {
		return nil, command.ErrInvalidCommandType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	profile, err := decodeProfile(cmd.Type, cmd.Profile)
	if err != nil {
		return nil, err
	}
	return h.uow.Execute(ctx, providers.NewCatalogProvider, func(p repository.RepositoryProvider, exec uow.Execution) (any, error) {
		cp, ok := p.(catalog.CatalogProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}
		m, err := material.New(orgID, cmd.Type, cmd.Name, profile)
		if err != nil {
			return nil, err
		}
		m.Brand = cmd.Brand
		m.Category = cmd.Category
		if err := cp.Materials().Save(ctx, m); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(m)
		return response.Id(m.ID), nil
	})
}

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

// Archive
// @Summary Архивировать материал
// @Tags catalog
// @Router /api/commands/catalog.material.archive [post]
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
		m, err := cp.Materials().GetByID(ctx, cmd.ID, orgID)
		if err != nil {
			return nil, err
		}
		if m == nil {
			return nil, ErrMaterialNotFound
		}
		if err := m.Archive(); err != nil {
			return nil, err
		}
		if err := cp.Materials().Save(ctx, m); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(m)
		return response.Id(m.ID), nil
	})
}
