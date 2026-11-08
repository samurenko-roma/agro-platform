package valueobject

// Range — диапазон [Min, Max]. Nil-поля = «не задано».
type Range struct {
	Min *float64 `json:"Min,omitempty"`
	Max *float64 `json:"Max,omitempty"`
}

// IsZero — true, если ни Min, ни Max не заданы.
func (r Range) IsZero() bool {
	return r.Min == nil && r.Max == nil
}

// IsInvalid — true, если оба заданы и Min > Max.
func (r Range) IsInvalid() bool {
	if r.Min == nil || r.Max == nil {
		return false
	}
	return *r.Min > *r.Max
}

// IsValid — !IsInvalid. Удобно для проверок.
func (r Range) IsValid() bool {
	return !r.IsInvalid()
}
