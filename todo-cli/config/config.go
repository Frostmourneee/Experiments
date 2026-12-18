package config

import (
	"os"
	"path/filepath"
	"strconv"
)

type ActionEnum string
type AddText string
type TaskId int

const (
	ShowAction      ActionEnum = "show"
	SShowAction     ActionEnum = "Show"
	AddAction       ActionEnum = "add"
	AAddAction      ActionEnum = "Add"
	RemoveAction    ActionEnum = "remove"
	RRemoveAction   ActionEnum = "Remove"
	ChangeAction    ActionEnum = "change"
	CChangeAction   ActionEnum = "Change"
	TransferAction  ActionEnum = "transfer"
	TTransferAction ActionEnum = "Transfer"
	SwapAction      ActionEnum = "swap"
	SSwapAction     ActionEnum = "Swap"
)

const (
	TodoFile  = "tasks.txt"
	TTodoFile = "tasks_big.txt"
)

// I got only difficulties due to custom types here. Should i still use them?
// In what situatuins?
// Difficulties caused by wrong dependencies.  It should be
// domain types not of config
// Also there is no need in pointers here! DOn't do that
// merely cause of idiomatic pattern
type Config struct {
	Action ActionEnum

	Text *AddText
	Id1  *TaskId
	Id2  *TaskId
	Ids  []TaskId

	Path1 string
	Path2 string
}

func ParseConfig(args []string) (Config, error) {
	fr, err := InitFlagReceiver(args)
	if err != nil {
		return Config{}, err
	}

	// Do we need such tmp vars? of cfg.text = ...
	// would be better?
	// No, we needn't
	var Action ActionEnum
	var text *AddText
	var id1 *TaskId
	var id2 *TaskId
	var ids []TaskId
	var Path1 string
	var Path2 string

	basePath, err := BuildPath()
	if err != nil {
		return Config{}, err
	}

	switch {
	case fr.setFlags[showFlag], fr.setFlags[sFlag]:
		Action = ShowAction
		Path1 = filepath.Join(basePath, TodoFile)
	case fr.setFlags[ShowFlag], fr.setFlags[SFlag]:
		Action = SShowAction
		Path1 = filepath.Join(basePath, TTodoFile)
	case fr.setFlags[addFlag], fr.setFlags[aFlag]:
		Action = AddAction
		text = new(AddText(fr.add))
		Path1 = filepath.Join(basePath, TodoFile)
	case fr.setFlags[AddFlag], fr.setFlags[AFlag]:
		Action = AAddAction
		text = new(AddText(fr.Add))
		Path1 = filepath.Join(basePath, TTodoFile)
	case fr.setFlags[removeFlag], fr.setFlags[rFlag]:
		Action = RemoveAction
		receivedIds, err := removeArgs(fr.nargs)
		if err != nil {
			return Config{}, err
		}
		ids = receivedIds
		Path1 = filepath.Join(basePath, TodoFile)
	case fr.setFlags[RemoveFlag], fr.setFlags[RFlag]:
		Action = RRemoveAction
		receivedIds, err := removeArgs(fr.nargs)
		if err != nil {
			return Config{}, err
		}
		ids = receivedIds
		Path1 = filepath.Join(basePath, TTodoFile)
	case fr.setFlags[cFlag]:
		Action = ChangeAction
		id1 = new(TaskId(fr.change))
		Path1 = filepath.Join(basePath, TodoFile)
	case fr.setFlags[CFlag]:
		Action = CChangeAction
		id1 = new(TaskId(fr.Change))
		Path1 = filepath.Join(basePath, TTodoFile)
	case fr.setFlags[tsFlag]:
		Action = TransferAction
		id1 = new(TaskId(fr.transfer))
		Path1 = filepath.Join(basePath, TodoFile)
		Path2 = filepath.Join(basePath, TTodoFile)
	case fr.setFlags[tSFlag]:
		Action = TTransferAction
		id1 = new(TaskId(fr.Transfer))
		Path1 = filepath.Join(basePath, TTodoFile)
		Path2 = filepath.Join(basePath, TodoFile)
	case len(fr.nargs) == 2:
		if fr.setFlags[SwapFlag] {
			Action = SSwapAction
			id1 = new(TaskId(toInt(fr.nargs[0])))
			id2 = new(TaskId(toInt(fr.nargs[1])))
			Path1 = filepath.Join(basePath, TTodoFile)
			break
		}

		Action = SwapAction
		id1 = new(TaskId(toInt(fr.nargs[0])))
		id2 = new(TaskId(toInt(fr.nargs[1])))
		Path1 = filepath.Join(basePath, TodoFile)
	default:
		return Config{}, ErrInvalidArgs
	}

	cfg := Config{Action, text, id1, id2, ids, Path1, Path2}

	return cfg, nil
}

func BuildPath() (string, error) {
	dataDir := os.Getenv("XDG_DATA_HOME")

	if dataDir == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}

		dataDir = filepath.Join(homeDir, ".local", "share")
	}

	return filepath.Join(dataDir, "todo"), nil
}

func removeArgs(args []string) ([]TaskId, error) {
	ids := make([]TaskId, len(args))
	for i, arg := range args {
		id, err := strconv.Atoi(arg)
		if err != nil {
			return nil, err
		}
		ids[i] = TaskId(id)
	}

	return ids, nil
}
