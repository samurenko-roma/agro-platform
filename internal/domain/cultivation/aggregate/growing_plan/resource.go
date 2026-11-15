package growingplan

// Resource — ресурс, который тратится в операции.
type Resource struct {
	Type    ResourceType `json:"type"`
	Name    string       `json:"name"`
	Amount  float64      `json:"amount"`
	Unit    string       `json:"unit"`
	PerArea bool         `json:"perArea"`
}

func (r Resource) Validate() error {
	if !r.Type.IsValid() {
		return ErrInvalidResourceType
	}
	if r.Name == "" {
		return ErrResourceNameRequired
	}
	if r.Amount < 0 {
		return ErrInvalidResourceAmount
	}
	if r.Unit == "" {
		return ErrResourceUnitRequired
	}
	return nil
}
