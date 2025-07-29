package main

import (
	"fmt"
	"os"
	"strings"

	"ccesarfp.com/dsa-tools/internal/commands"
	"ccesarfp.com/dsa-tools/internal/utils"
)

func main() {
	os.Exit(run())
}

func run() int {
	if len(os.Args) < 2 {
		fmt.Println("No command provided.")
		fmt.Println(strings.Repeat("-", 60))
		commands.HelpCommand()
		return 1
	}

	command := os.Args[1]
	args := os.Args[2:]

	if err := commands.Dispatch(command, args); err != nil {
		fmt.Printf(utils.ApplyColor(utils.Red, "\nError: \n%v"), err)
		return 1
	}
	return 0
}
