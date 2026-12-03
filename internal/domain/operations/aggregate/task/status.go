package task

type Status string

const (
	Todo       Status = "TODO"
	InProgress Status = "IN_PROGRESS"
	Done       Status = "DONE"
	Cancelled  Status = "CANCELLED"
)

// IsTerminal — задача завершена (Done/Cancelled), дальше переходы запрещены.
func (s Status) IsTerminal() bool {
	return s == Done || s == Cancelled
}

// IsValid — известный статус.
func (s Status) IsValid() bool {
	switch s {
	case Todo, InProgress, Done, Cancelled:
		return true
	}
	return false
}

// String — для логов/JSON.
func (s Status) String() string {
	return string(s)
}
