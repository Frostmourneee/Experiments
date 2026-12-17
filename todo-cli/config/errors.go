package config

import "errors"

var (
	ErrEmptyArgs        = errors.New("empty ergs list")
	ErrInvalidArgs      = errors.New("invalid args parsed")
	ErrInvalidRemoveIds = errors.New("invalid args for remove command")
	ErrNonPositiveId    = errors.New("id of the task can't be non-positive")
)
