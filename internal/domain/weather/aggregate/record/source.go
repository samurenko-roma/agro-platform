package record

type Source string

const (
	SourceOpenMeteo Source = "OPEN_METEO"
	SourceSensor    Source = "SENSOR"
	SourceCustom    Source = "CUSTOM"
)

func (s Source) IsValid() bool {
	switch s {
	case SourceOpenMeteo, SourceSensor, SourceCustom:
		return true
	}
	return false
}
