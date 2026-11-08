package cultivateditem

import (
	"encoding/json"

	"github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
)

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
