package app

import (
	"strconv"
	"strings"
)

type TermString string
type ExplString string

func ParseAddArgs(args []string) (TermString, ExplString, error) {
	if len(args) >= 3 && (args[0] == "to" || args[0] == "To") {
		expl := strings.Join(args[2:], " ")
		return TermString("To " + args[1]), ExplString(capitalize(expl)), nil
	}

	expl := strings.Join(args[1:], " ")
	return TermString(capitalize(args[0])), ExplString(capitalize(expl)), nil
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

func Join(words []string) string {
	return strings.Join(words, " ")
}

type lineTransform func(ItemID, string) (string, bool)
