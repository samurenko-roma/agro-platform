package asset

import (
	"encoding/json"

	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/asset"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type CreateCommand struct {
	Type     asset.Type      `json:"type" validate:"required"`
	Name     string          `json:"name" validate:"required"`
	Brand    *string         `json:"brand,omitempty"`
	Category *string         `json:"category,omitempty"`
	Profile  json.RawMessage `json:"profile" validate:"required"`
}

type UpdateCommand struct {
	ID       vo.ID           `json:"id" validate:"required"`
	Name     *string         `json:"name,omitempty"`
	Brand    *string         `json:"brand,omitempty"`
	Category *string         `json:"category,omitempty"`
	Profile  json.RawMessage `json:"profile,omitempty"`
}

type ArchiveCommand struct {
	ID vo.ID `json:"id" validate:"required"`
}

func decodeProfile(t asset.Type, raw json.RawMessage) (asset.Profile, error) {
	switch t {
	case asset.TypeEquipment:
		var p asset.EquipmentProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case asset.TypeMachinery:
		var p asset.MachineryProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case asset.TypeConsumable:
		var p asset.ConsumableProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case asset.TypeSparePart:
		var p asset.SparePartProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case asset.TypeTool:
		var p asset.ToolProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	default:
		return nil, asset.ErrInvalidType
	}
}
