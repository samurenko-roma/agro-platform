package productionunit

import "errors"

var (
	ErrHasActiveChildren = errors.New("cannot archive: unit has active (non-archived) children")
)
