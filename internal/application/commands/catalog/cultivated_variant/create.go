package cultivatedvariant

import (
	"context"
	"encoding/json"

	"github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	cultivateditem "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
	cultivatedvariant "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_variant"
	catalog "github.com/samurenkoroma/agro-platform/internal/domain/catalog/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type CreateVariantCommand struct {
	CultivatedItemID vo.ID           `json:"cultivatedItemId" validate:"required"`
	Name             string          `json:"name" validate:"required"`
	VariantType      string          `json:"variantType" validate:"required,oneof=VARIETY BREED STRAIN"`
	VariantProfile   json.RawMessage `json:"variantProfile,omitempty" swaggertype:"object"`
	Breeder          *string         `json:"breeder,omitempty"`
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
		return nil, ErrInvalidVariantType
	}

	var profile cultivatedvariant.VariantProfile
	if len(cmd.VariantProfile) > 0 && string(cmd.VariantProfile) != "null" {
		p, err := decodeVariantProfile(variantType, cmd.VariantProfile)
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

		item, err := catalogProvider.CultivatedItems().GetByID(ctx, cmd.CultivatedItemID)
		if err != nil {
			return nil, err
		}

		// Кросс-агрегатная проверка: variantType совместим с kind родителя
		if !isVariantTypeCompatible(item.Kind, variantType) {
			return nil, ErrIncompatibleVariant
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

func decodeVariantProfile(t cultivatedvariant.VariantType, raw json.RawMessage) (cultivatedvariant.VariantProfile, error) {
	switch t {
	case cultivatedvariant.VariantTypeVariety:
		var p cultivatedvariant.VarietyProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case cultivatedvariant.VariantTypeBreed:
		var p cultivatedvariant.BreedProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case cultivatedvariant.VariantTypeStrain:
		var p cultivatedvariant.StrainProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	}
	return nil, ErrInvalidVariantType
}

func isVariantTypeCompatible(kind cultivateditem.Kind, t cultivatedvariant.VariantType) bool {
	switch kind {
	case cultivateditem.KindPlant:
		return t == cultivatedvariant.VariantTypeVariety
	case cultivateditem.KindMushroom:
		return t == cultivatedvariant.VariantTypeStrain
	case cultivateditem.KindAnimal:
		return t == cultivatedvariant.VariantTypeBreed
	}
	return false
}
