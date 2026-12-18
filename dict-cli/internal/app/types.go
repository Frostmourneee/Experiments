package app

import (
	"strconv"
	"strings"
)

type TermString string
type ExplString string

func ParseAddArgs(args []string) (TermString, ExplString, error) {
	if len(args) == 3 && args[0] == "to" {
		expl := strings.Join(args[2:], "")
		return TermString("to" + args[1]), ExplString(expl), nil
	}

	expl := strings.Join(args[1:], "")
	return TermString(args[0]), ExplString(expl), nil
}

type ItemID int

func ParseID(str string) (ItemID, error) {
	val, err := strconv.Atoi(str)
	if err != nil {
		return 0, err
	}

	if val <= 0 {
		return 0, ErrNonPositiveID
	}

	return ItemID(val), err
}

func ParseIDs(args []string) ([]ItemID, error) {
	ids := make([]ItemID, len(args))
	for i, word := range args {
		id, err := ParseID(word)

		if err != nil {
			return nil, err
		}

		ids[i] = ItemID(id)
	}

	return ids, nil
}
