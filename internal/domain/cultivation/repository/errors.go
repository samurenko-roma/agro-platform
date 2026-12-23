package repository

import "errors"

var (
	ErrGrowingPlanNotFound = errors.New("growing plan not found")
	ErrBatchNotFound       = errors.New("batch not found")
)
