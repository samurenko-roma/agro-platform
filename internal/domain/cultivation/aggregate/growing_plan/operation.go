package growingplan

// Operation — конкретное действие внутри этапа.
// Трудозатраты (workHours) намеренно отсутствуют: план — это «рецепт»
// (что, когда, сколько), а время зависит от площади/техники/исполнителя.
// Трудозатраты — ответственность Planting (частный случай).
type Operation struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`

	Recurrence *Recurrence `json:"recurrence,omitempty"`
	Resources  []Resource  `json:"resources,omitempty"`
	Conditions *string     `json:"conditions,omitempty"`
}

func (o Operation) Validate() error {
	if o.ID == "" {
		return ErrOperationIDRequired
	}
	if o.Name == "" {
		return ErrOperationNameRequired
	}
	if o.Recurrence != nil {
		if err := o.Recurrence.Validate(); err != nil {
			return err
		}
	}
	for _, r := range o.Resources {
		if err := r.Validate(); err != nil {
			return err
		}
	}
	return nil
}
