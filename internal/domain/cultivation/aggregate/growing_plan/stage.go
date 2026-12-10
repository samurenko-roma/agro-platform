package growingplan

import vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"

// Stage — этап плана выращивания.
type Stage struct {
	ID          string    `json:"id"` // локальный id
	Order       int       `json:"order"`
	Type        StageType `json:"type"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`

	OffsetDays   *int `json:"offsetDays,omitempty"`   // от начала плана
	DurationDays *int `json:"durationDays,omitempty"` // длительность этапа

	Operations []Operation `json:"operations,omitempty"`
}

func (s *Stage) Validate() error {
	if s.ID == "" {
		return ErrStageIDRequired
	}
	if s.Order < 0 {
		return ErrInvalidStageOrder
	}
	if !s.Type.IsValid() {
		return ErrInvalidStageType
	}
	if s.Name == "" {
		return ErrStageNameRequired
	}
	if s.OffsetDays != nil && *s.OffsetDays < 0 {
		return ErrInvalidStageOffset
	}
	if s.DurationDays != nil && *s.DurationDays < 0 {
		return ErrInvalidStageDuration
	}
	for _, o := range s.Operations {
		if err := o.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func (s *Stage) SetID(i int) {
	s.ID = vo.NewSimpleId("s", i)
}
