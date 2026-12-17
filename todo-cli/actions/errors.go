package action

import "errors"

var (
	ErrNonPositiveId       = errors.New("id of the task can't be non-positive")
	ErrCantCountLines      = errors.New("error while counting file lines")
	ErrTaskIdNotFound      = errors.New("provided id exceeds task number")
	ErrNoChangeActionInput = errors.New("provided no input for change line")
)
