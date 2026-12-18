package cli

import "errors"

var (
	ErrNoArgsProvided            = errors.New("no args were provided")
	ErrShowFlagReceivedArgs      = errors.New("show shouldn't receive any args")
	ErrNotEnoughWords            = errors.New("add command needs at least 2 args")
	ErrInvalidArgsAmountToChange = errors.New("change needs only 1 argument")
	ErrInvalidArgsAmountToFind   = errors.New("find needs only 1 argument")
	ErrUnknownCommand            = errors.New("provided unknown command")
)
