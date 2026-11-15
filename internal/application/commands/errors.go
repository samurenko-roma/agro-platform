package commands

import "errors"

var (
	ErrInvalidCommandType = errors.New("invalid command type")
	ErrCommandNotFound    = errors.New("command handler not found")
)
