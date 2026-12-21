package app

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

type Application struct {
	dictPath string
	input    io.Reader
	output   io.Writer
}

func (app *Application) find(needle string) error {
	f, err := os.Open(app.dictPath)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for _, haystack := range idxScan(scanner) {
		if strings.Contains(haystack, needle) {
			fmt.Fprintln(app.output, haystack)
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	return nil
}

func (app *Application) remove(ids []ItemID) error {
	unique := make(map[ItemID]struct{})
	for _, id := range ids {
		unique[id] = struct{}{}
	}

	remover := func(id ItemID, line string) (string, bool) {
		_, contains := unique[id]
		return line, contains
	}

	return rewriteFile(app.dictPath, remover)
}

func (app *Application) change(id ItemID) error {
	f, err := os.Open(app.dictPath)
	if err != nil {
		return err
	}
	defer f.Close()

	var line string
	scanner := bufio.NewScanner(f)
	for i, str := range idxScan(scanner) {
		if i == id {
			line = str
			break
		}
	}

	if line == "" {
		return ErrIDNotFound
	}

	fmt.Fprintf(app.output, "Line to change: %s\n", line)
	fmt.Fprint(app.output, "Edit: ")

	input := bufio.NewScanner(app.input)
	if !input.Scan() {
		if err := input.Err(); err != nil {
			return err
		}

		return ErrNoChangeInput
	}

	newline := input.Text()
	term, expl, found := strings.Cut(newline, separator)
	if !found || term == "" || expl == "" {
		return ErrInvalidChangeLine
	}
	newline = capitalize(term) + separator + capitalize(expl)

	changer := func(idx ItemID, line string) (string, bool) {
		if idx == id {
			return newline, false
		}

		return line, false
	}
	return rewriteFile(app.dictPath, changer)
}

// func (app *Application) changeLine(id ItemID, newline string) error {
// 	changer := lineChanger{lineID: id, newline: newline}
//
// 	return rewriteFile(app.dictPath, changer)
// }

func (app *Application) add(term TermString, expl ExplString) error {
	if term == "" || expl == "" {
		return ErrEmptyArg
	}
	f, err := os.OpenFile(app.dictPath, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err := fmt.Fprintf(f, "%s%s%s\n", term, separator, expl); err != nil {
		return err
	}

	return nil
}

func (app *Application) show() error {
	f, err := os.Open(app.dictPath)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	buf := bufio.NewWriter(app.output)
	for i, str := range idxScan(scanner) {
		term, expl, found := strings.Cut(str, separator)
		if !found {
			return ErrSeparatorNotFound
		}
		_, err := fmt.Fprintf(buf, "%v. %s %s %s\n", i, term, greenStr(sepsymb), expl)
		if err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	if err := buf.Flush(); err != nil {
		return err
	}

	return nil
}

func NewApplication(path string, r io.Reader, w io.Writer) (*Application, error) {
	if err := ensureFile(path); err != nil {
		return nil, err
	}

	return &Application{
			dictPath: path,
			input:    r,
			output:   w,
		},
		nil
}

func capitalize(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}

	r[0] = unicode.ToUpper(r[0])

	return string(r)
}
