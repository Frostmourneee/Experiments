// should I store both files in COnfig? Or should I exclude filepathes from it and only do that in specific
// func like Show() or SShow()?
package action

import (
	"bufio"
	"fmt"
	"iter"
	"os"
	"path/filepath"
	"slices"

	cfg "github.com/Frostmourneee/Experiments/todo-cli/config"
)

func ProcessAction(config cfg.Config) error {
	if err := ensureFile(config.Path1); err != nil {
		return err
	}

	switch act := config.Action; act {
	case cfg.ShowAction, cfg.SShowAction:
		{
			return Show(config.Path1)
		}
	case cfg.AddAction, cfg.AAddAction:
		{
			return Add(string(*config.Text), config.Path1)
		}
	case cfg.RemoveAction, cfg.RRemoveAction:
		{
			linesCount, err := CountLines(config.Path1)
			if err != nil {
				return ErrCantCountLines
			}

			if slices.ContainsFunc(
				config.Ids,
				func(id cfg.TaskId) bool { return id <= 0 },
			) {
				return ErrNonPositiveId
			}

			if slices.ContainsFunc(
				config.Ids,
				func(id cfg.TaskId) bool { return id > cfg.TaskId(linesCount) },
			) {
				return ErrTaskIdNotFound
			}

			cast := func(id cfg.TaskId) int {
				return int(id)
			}

			return Remove(MapSlice(config.Ids, cast), config.Path1)
		}
	case cfg.ChangeAction, cfg.CChangeAction:
		{
			id := int(*config.Id1)
			if id <= 0 {
				return ErrNonPositiveId
			}

			linesCount, err := CountLines(config.Path1)
			if err != nil {
				return ErrCantCountLines
			}

			if id > linesCount {
				return ErrTaskIdNotFound
			}

			return Change(id, config.Path1)
		}
	case cfg.TransferAction, cfg.TTransferAction:
		{
			if err := ensureFile(config.Path2); err != nil {
				return err
			}

			id := int(*config.Id1)
			if id <= 0 {
				return ErrNonPositiveId
			}

			linesCount, err := CountLines(config.Path1)
			if err != nil {
				return ErrCantCountLines
			}

			if linesCount < id {
				return ErrTaskIdNotFound
			}

			return Transfer(id, config.Path1, config.Path2)
		}
	case cfg.SwapAction, cfg.SSwapAction:
		{
			id1 := int(*config.Id1)
			id2 := int(*config.Id2)
			if id1 <= 0 || id2 <= 0 {
				return ErrNonPositiveId
			}

			linesCount, err := CountLines(config.Path1)
			if err != nil {
				return ErrCantCountLines
			}

			if max(id1, id2) > linesCount {
				return ErrTaskIdNotFound
			}

			return Swap(id1, id2, config.Path1)
		}
	}

	return nil
}

func ensureFile(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("can't create a data dir %w", err)
	}

	f, err := os.OpenFile(path, os.O_RDONLY|os.O_CREATE, 0o600)
	if err != nil {
		return fmt.Errorf("can't create a file %w", err)
	}
	defer f.Close()

	return nil
}

func ScanWrapper(scanner *bufio.Scanner) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		i := 0
		for scanner.Scan() {
			if !yield(i, scanner.Text()) {
				return
			}
			i++
		}
	}
}

func CountLines(path string) (int, error) {
	f, err := os.OpenFile(path, os.O_RDONLY, 0o600)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	count := 0
	for scanner.Scan() {
		count++
	}

	if scanner.Err() != nil {
		return 0, scanner.Err()
	}

	return count, nil
}

func MapSlice[S ~[]E, E, V any](s S, wodoo func(E) V) []V {
	res := make([]V, len(s))
	for i, val := range s {
		res[i] = wodoo(val)
	}

	return res
}
