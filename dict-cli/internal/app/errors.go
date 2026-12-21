package app

import (
	"errors"
	"fmt"
)

var (
	ErrNonPositiveID     = errors.New("number of item should be > 0")
	ErrSeparatorNotFound = errors.New("dict item doesn't have separator")
	ErrEmptyArg          = errors.New("args can't be an empty string")
	ErrIDNotFound        = errors.New("requested ID not found")
	ErrNoChangeInput     = errors.New("user provided no input")
	ErrInvalidChangeLine = fmt.Errorf("provided newline doesn't contain %q", separator)
)
