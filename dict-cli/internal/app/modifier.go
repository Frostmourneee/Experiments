// Interesting idea but too heavy for this task to create entities
package app

import (
	"fmt"
	"io"
	"slices"
)

type stringModifier interface {
	modify(string, ItemID) string
	fprintln(io.Writer, string) error
}

type remover struct {
	ids []ItemID
}

func (r remover) modify(line string, idx ItemID) string {
	if slices.Contains(r.ids, idx) {
		return ""
	}

	return line
}

func (r remover) fprintln(w io.Writer, s string) error {
	if s == "" {
		return nil
	}

	_, err := fmt.Fprintln(w, s)
	return err
}

type lineChanger struct {
	lineID  ItemID
	newline string
}

func (lc lineChanger) modify(line string, idx ItemID) string {
	if lc.lineID == ItemID(idx) {
		return lc.newline
	}

	return line
}

func (lc lineChanger) fprintln(w io.Writer, s string) error {
	_, err := fmt.Fprintln(w, s)
	return err
}
