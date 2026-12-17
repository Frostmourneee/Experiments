// Pollution of config
package action

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

func Change(id int, path string) error {
	cur, num, err1 := GetLine(id, path)
	if err1 != nil {
		return err1
	}

	var next string
	fmt.Print("Current line is: ", num, ". ", cur, "\n")
	fmt.Print("Edit: ")

	input := bufio.NewScanner(os.Stdin)
	// Same as scanner over file but there I've read all the strings
	// and here only one!
	if !input.Scan() {
		if err := input.Err(); err != nil {
			return err
		}

		return ErrNoChangeActionInput
	}

	next = input.Text()
	// No-op
	if next == "" {
		return nil
	}

	tmpName, err2 := ChangeInTmp(id, next, path)
	if err2 != nil {
		return err2
	}

	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		return err
	}

	return nil
}

func GetLine(id int, path string) (string, int, error) {
	f, errOpen := os.OpenFile(path, os.O_RDONLY, 0o600)
	if errOpen != nil {
		return "", 0, errOpen
	}
	defer f.Close()

	var line string
	var num int
	scanner := bufio.NewScanner(f)
	for i, cur := range ScanWrapper(scanner) {
		if i+1 == id {
			line = cur
			num = i + 1
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return "", 0, err
	}

	return line, num, nil
}

func ChangeInTmp(id int, line string, path string) (string, error) {
	f, errOpen := os.OpenFile(path, os.O_RDONLY, 0o600)
	if errOpen != nil {
		return "", errOpen
	}
	defer f.Close()

	tmp, errCreate := os.CreateTemp(filepath.Dir(path), "todo-*")
	if errCreate != nil {
		return "", errCreate
	}
	cleanTmp := true
	defer func() {
		tmp.Close()
		if cleanTmp {
			os.Remove(tmp.Name())
		}
	}()

	scanner := bufio.NewScanner(f)
	for i, cur := range ScanWrapper(scanner) {
		// How to avoid this hot-path second if?
		if i+1 == id {
			cur = line
		}

		fmt.Fprintln(tmp, cur)
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}

	cleanTmp = false
	return tmp.Name(), nil
}
