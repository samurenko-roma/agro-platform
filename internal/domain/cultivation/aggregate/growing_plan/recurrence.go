package growingplan

// Recurrence — периодичность операции.
// EveryDays: раз в N дней (обязательно).
// TimesPerDay: сколько раз в день (для животных: кормление 2–3 раза).
// MaxTimes: ограничение количества (nil = без ограничения).
type Recurrence struct {
	EveryDays   int  `json:"everyDays"`
	TimesPerDay *int `json:"timesPerDay,omitempty"`
	MaxTimes    *int `json:"maxTimes,omitempty"`
}

func (r Recurrence) Validate() error {
	if r.EveryDays <= 0 {
		return ErrInvalidRecurrence
	}
	if r.TimesPerDay != nil && *r.TimesPerDay <= 0 {
		return ErrInvalidRecurrence
	}
	if r.MaxTimes != nil && *r.MaxTimes < 0 {
		return ErrInvalidRecurrence
	}
	return nil
}
