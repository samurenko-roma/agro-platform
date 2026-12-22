package cultivatedvariant

import (
	"encoding/json"
)

type VariantType string

const (
	VariantTypeVariety VariantType = "VARIETY"
	VariantTypeBreed   VariantType = "BREED"
	VariantTypeStrain  VariantType = "STRAIN"
)

func (v VariantType) IsValid() bool {
	switch v {
	case VariantTypeVariety, VariantTypeBreed, VariantTypeStrain:
		return true
	}
	return false
}

func (v VariantType) String() string {
	return string(v)
}

func (v VariantType) DecodeProfile(raw json.RawMessage) (VariantProfile, error) {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil, err
	}
	if len(probe) == 0 {
		return nil, ErrProfileRequired
	}
	switch v {
	case VariantTypeVariety:
		var p VarietyProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case VariantTypeBreed:
		var p BreedProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case VariantTypeStrain:
		var p StrainProfile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	default:
		return nil, ErrInvalidVariantType
	}
}
