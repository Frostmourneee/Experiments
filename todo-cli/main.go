package main

import (
	"flag"
	"fmt"
	"os"

	action "github.com/Frostmourneee/Experiments/todo-cli/actions"
	"github.com/Frostmourneee/Experiments/todo-cli/config"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	cfg, err := config.ParseConfig(args)
	if err != nil {
		if err == flag.ErrHelp {
			return 0
		}

		fmt.Println("Error: ", err)
		return 2
	}

	if err := action.ProcessAction(cfg); err != nil {
		fmt.Println("Error: ", err)
		return 2
	}

	return 0
}
