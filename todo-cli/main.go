package main

import (
	"fmt"
	"os"

	action "github.com/Frostmourneee/Experiments/todo-cli/actions"
	"github.com/Frostmourneee/Experiments/todo-cli/config"
)

func main() {
	cfg, err := config.ParseConfig(os.Args[1:])
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	if err := action.ProcessAction(cfg); err != nil {
		fmt.Println("Error: ", err)
	}
}
