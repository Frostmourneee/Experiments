// How to reduce code repeats?
package app

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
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

	return nil
}

func (app *Application) remove(ids []ItemID) error {
	ids = slices.Clone(ids)
	slices.Sort(ids)
	ids = slices.Compact(ids)

	f, err := os.Open(app.dictPath)
	if err != nil {
		return err
	}
	defer f.Close()

	tmp, err := os.CreateTemp(filepath.Dir(app.dictPath), "dict-*")
	if err != nil {
		return err
	}
	cleanTmp := true
	defer func() {
		tmp.Close()
		if cleanTmp {
			os.Remove(tmp.Name())
		}
	}()

	scanner := bufio.NewScanner(f)
	buf := bufio.NewWriter(tmp)

	seenIdx := 0
	for idx, line := range idxScan(scanner) {
		if seenIdx < len(ids) && idx+1 == ids[seenIdx] {
			seenIdx++
			continue
		}

		fmt.Fprintln(buf, line)
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if err := buf.Flush(); err != nil {
		return err
	}

	tmp.Close()
	if err := os.Rename(tmp.Name(), app.dictPath); err != nil {
		return err
	}

	cleanTmp = false
	return nil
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
		if i+1 == id {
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
	return changeLine(id, newline, app.dictPath)
}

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
		_, err := fmt.Fprintf(buf, "%v. %s %s %s\n", i+1, term, greenStr(sepsymb), expl)
		if err != nil {
			return err
		}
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
