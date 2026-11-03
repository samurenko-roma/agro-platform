package cultivateditem

import (
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type CultivatedItem struct {
	ev.BaseAggregate
	ID             vo.ID
	Name           string
	Description    string
	LatinName      *string
	Kind           Kind
	Family         string
	Category       Category
	GrowingProfile GrowingProfile
	Metadata       vo.Metadata

	CreatedAt  time.Time
	UpdatedAt  time.Time
	ArchivedAt *time.Time
}

func New(name string, kind Kind, category Category, family string) (*CultivatedItem, error) {
	if !kind.IsValid() {
		return nil, ErrInvalidKind
	}
	if !category.IsValidFor(kind) {
		return nil, ErrInvalidCategory
	}
	now := time.Now()

	root := &CultivatedItem{
		ID:        vo.NewID(),
		Name:      name,
		Kind:      kind,
		Category:  category,
		Family:    family,
		Metadata:  vo.NewMetadata(),
		CreatedAt: now,
		UpdatedAt: now,
	}

	root.AddEvent(NewItemCreated(root.ID, kind))
	return root, nil
}

func (a *CultivatedItem) Rename(name string) {
	a.Name = name
	a.UpdatedAt = time.Now()
	a.AddEvent(NewItemRenamed(a.ID))
}

// SetGrowingProfile — устанавливает профиль. Может быть вызван и для nil → профиль.
func (a *CultivatedItem) SetGrowingProfile(profile GrowingProfile) error {
	if profile == nil {
		return ErrProfileRequired
	}
	if profile.Kind() != a.Kind {
		return ErrProfileKindMismatch
	}
	a.GrowingProfile = profile
	a.UpdatedAt = time.Now()
	a.AddEvent(NewGrowingProfileUpdated(a.ID))
	return nil
}

// ClearGrowingProfile — сбрасывает профиль (если нужно «очистить»).
func (a *CultivatedItem) ClearGrowingProfile() {
	a.GrowingProfile = nil
	a.UpdatedAt = time.Now()
	a.AddEvent(NewGrowingProfileCleared(a.ID))
}

// Validate — проверяет инварианты, включая «если профиль есть, он валиден».
func (a *CultivatedItem) Validate() error {
	if a.GrowingProfile != nil {
		if a.GrowingProfile.Kind() != a.Kind {
			return ErrProfileKindMismatch
		}
		if v, ok := a.GrowingProfile.(interface{ Validate() error }); ok {
			if err := v.Validate(); err != nil {
				return err
			}
		}
	}
	return nil
}

// Archive помечает культуру архивной. Идемпотентен: повторный вызов
// возвращает ErrAlreadyArchived без изменения состояния и без события.
func (a *CultivatedItem) Archive() error {
	if a.ArchivedAt != nil {
		return ErrAlreadyArchived
	}
	now := time.Now()
	a.ArchivedAt = &now
	a.UpdatedAt = now
	a.AddEvent(NewItemArchived(a.ID))
	return nil
}
