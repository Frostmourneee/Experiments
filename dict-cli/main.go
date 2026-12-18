package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/Frostmourneee/Experiments/dict-cli/internal/app"
	"github.com/Frostmourneee/Experiments/dict-cli/internal/cli"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, input io.Reader, output, errOutput io.Writer) int {
	command, err := cli.Parse(args)
	if err != nil {
		if err == cli.ErrHelp {
			cli.PrintUsage(output)
			return 0
		}

		fmt.Fprintln(errOutput, "Error: ", err)
		cli.PrintUsage(errOutput)
		return 2
	}

	dictPath, err := buildPath()
	if err != nil {
		fmt.Fprintln(errOutput, "Error: ", err)
		return 1
	}

	app, err := app.NewApplication(dictPath, input, output)
	if err != nil {
		fmt.Fprintln(errOutput, "Error: ", err)
		return 1
	}

	if err := command.Execute(app); err != nil {
		fmt.Fprintln(errOutput, "Error: ", err)
		return 1
	}

	return 0
}

func buildPath() (string, error) {
	dataDir := os.Getenv("XDG_DATA_HOME")

	if dataDir == "" {
		userDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}

		dataDir = filepath.Join(userDir, ".local", "share")
	}

	return filepath.Join(dataDir, "dict", "entries.txt"), nil
}
