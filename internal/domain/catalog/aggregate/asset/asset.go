package asset

import (
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type CatalogAsset struct {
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

func New(ownerID vo.ID, assetType Type, name string, profile Profile) (*CatalogAsset, error) {
	if ownerID.IsZero() {
		return nil, ErrOwnerRequired
	}
	if !assetType.IsValid() {
		return nil, ErrInvalidType
	}
	if name == "" {
		return nil, ErrNameRequired
	}
	if profile == nil {
		return nil, ErrProfileRequired
	}
	if profile.AssetType() != assetType {
		return nil, ErrProfileTypeMismatch
	}
	if err := profile.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	m := &CatalogAsset{
		ID:        vo.NewID(),
		OwnerID:   ownerID,
		Type:      assetType,
		Name:      name,
		Profile:   profile,
		Metadata:  vo.NewMetadata(),
		CreatedAt: now,
		UpdatedAt: now,
	}
	m.AddEvent(NewAssetCreated(m.ID, assetType))
	return m, nil
}

func (m *CatalogAsset) SetProfile(p Profile) error {
	if p == nil {
		return ErrProfileRequired
	}
	if p.AssetType() != m.Type {
		return ErrProfileTypeMismatch
	}
	if err := p.Validate(); err != nil {
		return err
	}
	m.Profile = p
	m.UpdatedAt = time.Now()
	m.AddEvent(NewAssetProfileUpdated(m.ID))
	return nil
}

func (m *CatalogAsset) Archive() error {
	if m.ArchivedAt != nil {
		return ErrAlreadyArchived
	}
	now := time.Now()
	m.ArchivedAt = &now
	m.UpdatedAt = now
	m.AddEvent(NewAssetArchived(m.ID))
	return nil
}
