package cultivateditem

import (
	"encoding/json"

	cultivateditem "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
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
type UpdateProfileCommand struct {
	ID             vo.ID           `json:"id" validate:"required"`
	GrowingProfile json.RawMessage `json:"growingProfile" validate:"required"`
}

type ArchiveCommand struct {
	ID vo.ID `json:"id" validate:"required"`
}

// decodeGrowingProfile — type switch по kind, распаковка JSON в нужный профиль.
func decodeGrowingProfile(kind cultivateditem.Kind, raw json.RawMessage) (cultivateditem.GrowingProfile, error) {
	switch kind {
	case cultivateditem.KindPlant:
		var wrapper struct {
			Agronomy cultivateditem.AgronomyProfile `json:"agronomy"`
		}
		if err := json.Unmarshal(raw, &wrapper); err != nil {
			return nil, err
		}
		if err := wrapper.Agronomy.Validate(); err != nil {
			return nil, err
		}
		return wrapper.Agronomy, nil
	case cultivateditem.KindMushroom:
		var wrapper struct {
			Mycology cultivateditem.MycologyProfile `json:"mycology"`
		}
		if err := json.Unmarshal(raw, &wrapper); err != nil {
			return nil, err
		}
		if err := wrapper.Mycology.Validate(); err != nil {
			return nil, err
		}
		return wrapper.Mycology, nil
	case cultivateditem.KindAnimal:
		var wrapper struct {
			Husbandry cultivateditem.HusbandryProfile `json:"husbandry"`
		}
		if err := json.Unmarshal(raw, &wrapper); err != nil {
			return nil, err
		}
		if err := wrapper.Husbandry.Validate(); err != nil {
			return nil, err
		}
		return wrapper.Husbandry, nil
	}
	return nil, ErrInvalidKind
}
