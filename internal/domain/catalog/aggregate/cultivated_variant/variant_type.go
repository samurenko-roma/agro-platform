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

func (v VariantType) DecodeProfile(raw json.RawMessage, p VariantProfile) error {
	if err := json.Unmarshal(raw, p); err != nil {
		return err
	}
	return p.Validate()
}
