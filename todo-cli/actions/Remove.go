// For some reason it always asks me for
// • Check the final tmp.Close() error before
// returning success.
// ???
package action

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

func Remove(ids []int, path string) error {
	// It would be better to remove firstly duplicates but still okay
	ids = slices.Clone(ids)
	slices.Sort(ids)
	ids = slices.Compact(ids)

	tmpName, err := TmpWithoutTasks(ids, path)
	if err != nil {
		return err
	}
	cleanTmp := true
	defer func() {
		if cleanTmp {
			os.Remove(tmpName)
		}
	}()

	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanTmp = false

	return nil
}

func TmpWithoutTasks(ids []int, path string) (string, error) {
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
	idx := 0
	for i, cur := range ScanWrapper(scanner) {
		// How to avoid this hot-path second if?
		if idx < len(ids) && i+1 == ids[idx] {
			idx++
			continue
		}

		fmt.Fprintln(tmp, cur)
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}

	cleanTmp = false
	return tmp.Name(), nil
}
