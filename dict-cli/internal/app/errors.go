package app

import "errors"

var (
	ErrNonPositiveID = errors.New("Number of item should be > 0")
)
