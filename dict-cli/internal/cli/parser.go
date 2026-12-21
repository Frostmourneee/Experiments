// This mix of NewCommand and Command{} is weird?
package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/Frostmourneee/Experiments/dict-cli/internal/app"
)

var ErrHelp = errors.New("help was requested")

func PrintUsage(w io.Writer) {
	fmt.Fprintln(w, `Usage:
	dict -s, show, --show: shows formatted dictionary
	dict -a, add, --add [2+ string] or [to + 2+ string]: add "word" + "translation/explanation" or add "to word" + "translation/explanation" (for verbs)
	dict -c, change, --change [id int]: change item with number id
	dict -r, remove, --remove [...id]: remove items with specified ids
	dict -f, find, --find [1 string]: show items who contains specified string
	`)
}

func Parse(args []string) (app.Command, error) {
	if len(args) == 0 {
		return nil, ErrNoArgsProvided
	}

	cmd, rest := args[0], args[1:]
	switch cmd {
	case "help", "-h", "--help":
		return nil, ErrHelp
	case "show", "-s", "--show":
		return show(rest)
	case "add", "-a", "--add":
		return add(rest)
	case "change", "-c", "--change":
		return change(rest)
	case "remove", "-r", "--remove":
		return remove(rest)
	case "find", "-f", "--find":
		return find(rest)
	default:
		return nil, fmt.Errorf("unknown command %q", cmd)
	}
}

func find(rest []string) (app.FindCommand, error) {
	if len(rest) == 0 {
		return app.FindCommand{}, ErrNoArgsProvided
	}

	str := app.Join(rest)
	return app.NewFindCommand(str), nil
}

func remove(rest []string) (app.RemoveCommand, error) {
	if len(rest) == 0 {
		return app.RemoveCommand{}, ErrNoArgsProvided
	}

	ids, err := app.ParseIDs(rest)
	if err != nil {
		return app.RemoveCommand{}, err
	}

	return app.NewRemoveCommand(ids), nil
}

func change(rest []string) (app.ChangeCommand, error) {
	if len(rest) != 1 {
		return app.ChangeCommand{}, ErrInvalidArgsAmountToChange
	}

	id, err := app.ParseID(rest[0])
	if err != nil {
		return app.ChangeCommand{}, err
	}

	return app.NewChangeCommand(id), nil
}

func add(rest []string) (app.AddCommand, error) {
	if len(rest) < 2 {
		return app.AddCommand{}, ErrNotEnoughWords
	}

	term, expl, err := app.ParseAddArgs(rest)
	if err != nil {
		return app.AddCommand{}, err
	}

	return app.NewAddCommand(term, expl), nil
}

func show(rest []string) (app.ShowCommand, error) {
	if len(rest) != 0 {
		return app.ShowCommand{}, ErrShowFlagReceivedArgs
	}

	return app.NewShowCommand(), nil
}
