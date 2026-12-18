// i copy paste opening the file coz don't know how to make it properly! ask gpt
// well it is basically okay. different commands do different things so no need
// for general file work
package action

import (
	"fmt"
	"os"
)

func Add(taskStr, path string) error {
	if taskStr == "" {
		return nil
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()

	fmt.Fprintln(f, taskStr)

	return nil
}
