package app

import (
	"bufio"
	"fmt"
	"iter"
	"os"
	"path/filepath"
)

const (
	Filepath  = "entries.txt"
	sepsymb   = "#"
	separator = " " + sepsymb + " "
)

type ColourFmt string

const (
	green ColourFmt = "\x1b[32m"
	reset ColourFmt = "\x1b[0m"
)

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

func idxScan(scanner *bufio.Scanner) iter.Seq2[ItemID, string] {
	return func(yield func(ItemID, string) bool) {
		if scanner == nil {
			return
		}

		line := 0
		for scanner.Scan() {
			if !yield(ItemID(line+1), scanner.Text()) {
				return
			}
			line++
		}
	}
}

func greenStr(str string) string {
	return fmt.Sprintf("%s%s%s", green, str, reset)
}

func rewriteFile(path string, transform lineTransform) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	tmp, err := os.CreateTemp(filepath.Dir(path), "dict-*")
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

	for idx, line := range idxScan(scanner) {
		line, skip := transform(idx, line)
		if skip {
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
	if err := os.Rename(tmp.Name(), path); err != nil {
		return err
	}

	cleanTmp = false
	return nil
}
