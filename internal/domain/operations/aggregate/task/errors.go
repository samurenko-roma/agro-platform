package task

import "errors"

var (
	ErrInvalidStatus    = errors.New("invalid task status transition")
	ErrAlreadyCompleted = errors.New("task already completed")
	ErrAlreadyCancelled = errors.New("task already cancelled")
)
