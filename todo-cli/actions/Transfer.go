// Pollution of config
// Think of buffering lines/replacing several writes!
// Weird that defer operates not only with files but with os too!
package action

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

func Transfer(id int, input, output string) error {
	tmpName, line, err1 := CreateTmpFromInput(id, input)
	if err1 != nil {
		return err1
	}

	keepTmp := true
	defer func() {
		if keepTmp {
			os.Remove(tmpName)
		}
	}()

	of, err2 := os.OpenFile(output, os.O_WRONLY|os.O_APPEND, 0o600)
	if err2 != nil {
		return err2
	}
	defer of.Close()

	if _, err := fmt.Fprintln(of, line); err != nil {
		return err
	}

	if err3 := os.Rename(tmpName, input); err3 != nil {
		return err3
	}

	keepTmp = false
	return nil
}

func CreateTmpFromInput(id int, input string) (string, string, error) {
	f, errOpen := os.OpenFile(input, os.O_RDONLY, 0o600)
	if errOpen != nil {
		return "", "", errOpen
	}
	defer f.Close()

	tmp, errCreate := os.CreateTemp(filepath.Dir(input), "todo-*")
	if errCreate != nil {
		return "", "", errCreate
	}
	defer tmp.Close()

	var line string
	scanner := bufio.NewScanner(f)
	for i, cur := range ScanWrapper(scanner) {
		if i+1 == id {
			line = cur
			continue
		}

		fmt.Fprintln(tmp, cur)
	}
	if err := scanner.Err(); err != nil {
		return "", "", err
	}

	return tmp.Name(), line, nil
}
