package config

import (
	"flag"
)

const (
	addFlag    string = "add"
	aFlag      string = "a"
	AddFlag    string = "Add"
	AFlag      string = "A"
	showFlag   string = "show"
	sFlag      string = "s"
	ShowFlag   string = "Show"
	SFlag      string = "S"
	removeFlag string = "remove"
	rFlag      string = "r"
	RemoveFlag string = "Remove"
	RFlag      string = "R"
	cFlag      string = "c"
	CFlag      string = "C"
	tsFlag     string = "ts"
	tSFlag     string = "tS"
	SwapFlag   string = "Swap"
)

type FlagReceiver struct {
	show, Show, remove, Remove, Swap   bool
	add, Add                           string
	change, Change, transfer, Transfer int

	setFlags map[string]bool
	nargs    []string
}

const (
	alias            = " (alias)"
	showUsage        = "show todo's list"
	showUsageAlias   = showUsage + alias
	ShowUsage        = "Show todo's list"
	ShowUsageAlias   = ShowUsage + alias
	addUsage         = "add todo with id"
	addUsageAlias    = addUsage + alias
	AddUsage         = "Add todo with id"
	AddUsageAlias    = AddUsage + alias
	removeUsage      = "remove ids from todo list"
	removeUsageAlias = removeUsage + alias
	RemoveUsage      = "Remove ids from todo list"
	RemoveUsageAlias = RemoveUsage + alias
	changeUsage      = "change todo with id"
	ChangeUsage      = "Change todo with id"
	transferUsage    = "transfer task with id from list to List"
	TransferUsage    = "transfer task with id from List to list"
	SwapUsage        = "Swap from Todo list"
)

func InitFlagReceiver(args []string) (FlagReceiver, error) {
	if len(args) == 0 {
		return FlagReceiver{}, ErrEmptyArgs
	}
	fs := flag.NewFlagSet("todo", flag.ContinueOnError)

	fr := FlagReceiver{}
	fs.BoolVar(&fr.show, showFlag, false, showUsage)
	fs.BoolVar(&fr.show, sFlag, false, showUsageAlias)

	fs.BoolVar(&fr.Show, ShowFlag, false, ShowUsage)
	fs.BoolVar(&fr.Show, SFlag, false, ShowUsageAlias)

	fs.StringVar(&fr.add, addFlag, "", addUsage)
	fs.StringVar(&fr.add, aFlag, "", addUsageAlias)

	fs.StringVar(&fr.Add, AddFlag, "", AddUsage)
	fs.StringVar(&fr.Add, AFlag, "", AddUsageAlias)

	fs.BoolVar(&fr.remove, removeFlag, false, removeUsage)
	fs.BoolVar(&fr.remove, rFlag, false, removeUsageAlias)

	fs.BoolVar(&fr.Remove, RemoveFlag, false, RemoveUsage)
	fs.BoolVar(&fr.Remove, RFlag, false, RemoveUsageAlias)

	fs.IntVar(&fr.change, cFlag, -1, changeUsage)
	fs.IntVar(&fr.Change, CFlag, -1, ChangeUsage)

	fs.IntVar(&fr.transfer, tsFlag, -1, transferUsage)
	fs.IntVar(&fr.Transfer, tSFlag, -1, TransferUsage)

	fs.BoolVar(&fr.Swap, SwapFlag, false, SwapUsage)

	if err := fs.Parse(args); err != nil {
		return FlagReceiver{}, err
	}

	// As only RO then we need no copy here. Or should I make a guard still?
	fr.nargs = fs.Args()
	fr.setFlags = make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		fr.setFlags[f.Name] = true
	})

	return fr, nil
}
