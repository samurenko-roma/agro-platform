package material

import (
	"encoding/json"

	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/material"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type CreateCommand struct {
	Type     material.Type   `json:"type" validate:"required"`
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

func decodeProfile(t material.Type, raw json.RawMessage) (material.Profile, error) {
	switch t {
	case material.TypeFertilizer:
		var p material.FertilizerProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case material.TypePesticide:
		var p material.PesticideProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case material.TypeSubstrate:
		var p material.SubstrateProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case material.TypeSoilAmendment:
		var p material.SoilAmendmentProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case material.TypeSeedLot:
		var p material.SeedLotProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case material.TypeFeed:
		var p material.FeedProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case material.TypeMedicine:
		var p material.MedicineProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case material.TypePackaging:
		var p material.PackagingProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case material.TypeBiological:
		var p material.BiologicalProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case material.TypeOther:
		var p material.OtherProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	default:
		return nil, material.ErrInvalidType
	}
}
