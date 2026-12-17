// Pollution of config
// can do it via two whole scans; can't I do that via one scan and then two seek writes?
package action

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

func Swap(id1, id2 int, path string) error {
	if id1 == id2 {
		return nil
	}
	id1, id2 = min(id1, id2), max(id1, id2)

	line1, line2, err1 := GetTwoLines(id1, id2, path)
	if err1 != nil {
		return err1
	}

	tmpName, err2 := SwapTwoLinesInTmp(id1, id2, line1, line2, path)
	if err2 != nil {
		return err2
	}
	cleanTmp := true
	defer func() {
		if cleanTmp {
			os.Remove(tmpName)
		}
	}()

	if err3 := os.Rename(tmpName, path); err3 != nil {
		return err3
	}
	cleanTmp = false

	return nil
}

func SwapTwoLinesInTmp(id1, id2 int, line1, line2, path string) (string, error) {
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
		switch i + 1 {
		case id1:
			fmt.Fprintln(tmp, line2)
		case id2:
			fmt.Fprintln(tmp, line1)
		default:
			fmt.Fprintln(tmp, cur)
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}

	cleanTmp = false
	return tmp.Name(), nil
}

func GetTwoLines(id1, id2 int, input string) (string, string, error) {
	f, errOpen := os.OpenFile(input, os.O_RDONLY, 0o600)
	if errOpen != nil {
		return "", "", errOpen
	}
	defer f.Close()

	var line1 string
	var line2 string

	scanner := bufio.NewScanner(f)

Loop:
	for i, cur := range ScanWrapper(scanner) {
		switch i + 1 {
		case id1:
			line1 = cur
		case id2:
			{
				line2 = cur
				break Loop
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return "", "", err
	}

	return line1, line2, nil
}
