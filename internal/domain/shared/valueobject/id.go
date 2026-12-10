package valueobject

import (
	"fmt"

	"github.com/google/uuid"
)

type ID string

func NewID() ID {
	return ID(uuid.NewString())
}

func NewSimpleId(pref string, i int) string {
	return fmt.Sprintf("%s%d", pref, i)
}

func (i ID) String() string {
	return string(i)
}

func (i ID) IsZero() bool {
	return i == ""
}
