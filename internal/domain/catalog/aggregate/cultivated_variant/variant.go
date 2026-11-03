package cultivatedvariant

import (
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type CultivatedVariant struct {
	ev.BaseAggregate
	ID               vo.ID
	CultivatedItemID vo.ID
	Name             string
	Breeder          *string
	VariantType      VariantType
	VariantProfile   VariantProfile
	Metadata         vo.Metadata

	CreatedAt  time.Time
	UpdatedAt  time.Time
	ArchivedAt *time.Time
}

func New(itemID vo.ID, variantType VariantType, name string) (*CultivatedVariant, error) {
	now := time.Now()

	root := &CultivatedVariant{
		ID:               vo.NewID(),
		CultivatedItemID: itemID,
		VariantType:      variantType,
		Name:             name,
		Metadata:         vo.NewMetadata(),
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	root.AddEvent(NewVariantCreated(root.ID, variantType))
	return root, nil
}

func (v *CultivatedVariant) SetVariantProfile(profile VariantProfile) error {
	if profile == nil {
		return ErrProfileRequired
	}
	if profile.Type() != v.VariantType {
		return ErrProfileTypeMismatch
	}
	v.VariantProfile = profile
	v.UpdatedAt = time.Now()
	//v.AddEvent(NewProfileUpdated(v.ID))
	return nil
}

func (v *CultivatedVariant) ClearVariantProfile() {
	v.VariantProfile = nil
	v.UpdatedAt = time.Now()
	//v.AddEvent(NewProfileCleared(v.ID))
}

// Archive помечает сорт/породу/штамм архивным. Идемпотентен: повторный
// вызов возвращает ErrAlreadyArchived без изменения состояния и без события.
func (v *CultivatedVariant) Archive() error {
	if v.ArchivedAt != nil {
		return ErrAlreadyArchived
	}
	now := time.Now()
	v.ArchivedAt = &now
	v.UpdatedAt = now
	v.AddEvent(NewVariantArchived(v.ID))
	return nil
}
