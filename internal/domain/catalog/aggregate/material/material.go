package material

import (
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type CatalogMaterial struct {
	ev.BaseAggregate
	ID         vo.ID
	OwnerID    vo.ID
	Type       Type
	Name       string
	Brand      *string
	Category   *string
	Profile    Profile
	Metadata   vo.Metadata
	CreatedAt  time.Time
	UpdatedAt  time.Time
	ArchivedAt *time.Time
}

func New(ownerID vo.ID, materialType Type, name string, profile Profile) (*CatalogMaterial, error) {
	if ownerID.IsZero() {
		return nil, ErrOwnerRequired
	}
	if !materialType.IsValid() {
		return nil, ErrInvalidType
	}
	if name == "" {
		return nil, ErrNameRequired
	}
	if profile == nil {
		return nil, ErrProfileRequired
	}
	if profile.MaterialType() != materialType {
		return nil, ErrProfileTypeMismatch
	}
	if err := profile.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	m := &CatalogMaterial{
		ID:        vo.NewID(),
		OwnerID:   ownerID,
		Type:      materialType,
		Name:      name,
		Profile:   profile,
		Metadata:  vo.NewMetadata(),
		CreatedAt: now,
		UpdatedAt: now,
	}
	m.AddEvent(NewMaterialCreated(m.ID, materialType))
	return m, nil
}

func (m *CatalogMaterial) SetProfile(p Profile) error {
	if p == nil {
		return ErrProfileRequired
	}
	if p.MaterialType() != m.Type {
		return ErrProfileTypeMismatch
	}
	if err := p.Validate(); err != nil {
		return err
	}
	m.Profile = p
	m.UpdatedAt = time.Now()
	m.AddEvent(NewMaterialProfileUpdated(m.ID))
	return nil
}

func (m *CatalogMaterial) Archive() error {
	if m.ArchivedAt != nil {
		return ErrAlreadyArchived
	}
	now := time.Now()
	m.ArchivedAt = &now
	m.UpdatedAt = now
	m.AddEvent(NewMaterialArchived(m.ID))
	return nil
}
