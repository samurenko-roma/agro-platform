package record

type Kind string

const (
	KindCurrent    Kind = "CURRENT"
	KindForecast   Kind = "FORECAST"
	KindHistorical Kind = "HISTORICAL"
)

func (k Kind) IsValid() bool {
	switch k {
	case KindCurrent, KindForecast, KindHistorical:
		return true
	}
	return false
}
