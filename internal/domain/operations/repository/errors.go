package repository

import "errors"

var (
	ErrTaskNotFound      = errors.New("task not found")
	ErrOperationNotFound = errors.New("operation event not found")
)
