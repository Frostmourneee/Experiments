// i copy paste opening the file coz don't know how to make it properly! ask gpt
package action

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func Show(path string) error {
	f, err := os.OpenFile(path, os.O_RDONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	builder := strings.Builder{}

	for i, line := range ScanWrapper(scanner) {
		fmt.Fprint(&builder, i+1, ". ", line, "\n")
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scanner errored %w", err)
	}

	fmt.Print(builder.String())
	return nil
}
