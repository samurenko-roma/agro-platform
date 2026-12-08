package queries

import "errors"

var (
	ErrInvalidQueryType = errors.New("invalid query type")
	ErrQueryNotFound    = errors.New("query not registered")
)
