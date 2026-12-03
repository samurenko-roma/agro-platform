package task

type Priority string

const (
	Low      Priority = "LOW"
	Medium   Priority = "MEDIUM"
	High     Priority = "HIGH"
	Critical Priority = "CRITICAL"
)

// IsValid — известный приоритет.
func (p Priority) IsValid() bool {
	switch p {
	case Low, Medium, High, Critical:
		return true
	}
	return false
}
