package planting

// Stage — снапшот этапа из GrowingPlan на момент создания Planting.
// Отдельный тип (не импорт growingplan.Stage), чтобы домен planting
// не зависел от growing_plan. При ApplyPlan — маппинг.
//
// WorkHours отсутствует: трудозатраты — в домене operations.
type Stage struct {
	ID           string      `json:"id"`
	Order        int         `json:"order"`
	Type         string      `json:"type"` // PREPARATION/PLANTING/CARE/HARVEST/OTHER
	Name         string      `json:"name"`
	Description  *string     `json:"description,omitempty"`
	OffsetDays   *int        `json:"offsetDays,omitempty"`
	DurationDays *int        `json:"durationDays,omitempty"`
	Operations   []Operation `json:"operations,omitempty"`
}

type Operation struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Description *string     `json:"description,omitempty"`
	Recurrence  *Recurrence `json:"recurrence,omitempty"`
	Resources   []Resource  `json:"resources,omitempty"`
	Conditions  *string     `json:"conditions,omitempty"`
}

type Recurrence struct {
	EveryDays   int  `json:"everyDays"`
	TimesPerDay *int `json:"timesPerDay,omitempty"`
	MaxTimes    *int `json:"maxTimes,omitempty"`
}

type Resource struct {
	Type    string  `json:"type"` // WATER/FERTILIZER/.../OTHER
	Name    string  `json:"name"`
	Amount  float64 `json:"amount"`
	Unit    string  `json:"unit"`
	PerArea bool    `json:"perArea"`
}
