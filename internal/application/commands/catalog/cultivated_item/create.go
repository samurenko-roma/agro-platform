package cultivateditem

import (
	"context"
	"encoding/json"

	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
	catalog "github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type CreateItemCommand struct {
	Name           string          `json:"name" validate:"required"`
	LatinName      *string         `json:"latinName,omitempty"`
	Kind           string          `json:"kind" validate:"required,oneof=PLANT MUSHROOM ANIMAL"`
	Category       string          `json:"category" validate:"required"`
	Family         string          `json:"family" validate:"required"`
	GrowingProfile json.RawMessage `json:"growingProfile,omitempty"`
	Description    *string         `json:"description,omitempty"`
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
// @Router /api/commands/catalog.create_item [post]
func (h *Handler) Create(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*CreateItemCommand)
	if !ok {
		return nil, ErrInvalidKind
	}

	kind := cultivateditem.Kind(cmd.Kind)
	if !kind.IsValid() {
		return nil, ErrInvalidKind
	}
	category := cultivateditem.Category(cmd.Category)
	if !category.IsValid() {
		return nil, ErrInvalidCategory
	}

	var profile cultivateditem.GrowingProfile
	if len(cmd.GrowingProfile) > 0 && string(cmd.GrowingProfile) != "null" {
		p, err := decodeGrowingProfile(kind, cmd.GrowingProfile)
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

// decodeGrowingProfile — type switch по kind, распаковка JSON в нужный профиль.
func decodeGrowingProfile(kind cultivateditem.Kind, raw json.RawMessage) (cultivateditem.GrowingProfile, error) {
	switch kind {
	case cultivateditem.KindPlant:
		var p cultivateditem.AgronomyProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case cultivateditem.KindMushroom:
		var p cultivateditem.MycologyProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case cultivateditem.KindAnimal:
		var p cultivateditem.HusbandryProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	}
	return nil, ErrInvalidKind
}
