package main

import (
	"fmt"
	"os"
	"strings"

	"ccesarfp.com/dsa-tools/internal/cli"
	"ccesarfp.com/dsa-tools/internal/commands/help"
	"ccesarfp.com/dsa-tools/internal/core"
)

func main() {
	os.Exit(run())
}

func run() int {
	if len(os.Args) < 2 {
		fmt.Println("No command provided.")
		fmt.Println(strings.Repeat("-", 60))
		help.HelpCommand()
		return 1
	}

	command := os.Args[1]
	subcommand := ""
	if len(os.Args) > 2 {
		subcommand = os.Args[2]
	}

	args := []string{}
	if len(os.Args) > 3 {
		args = os.Args[3:]
	}

	if err := cli.Dispatch(command, args, subcommand); err != nil {
		fmt.Printf(core.ApplyColor(core.Red, "\nError: \n%v"), err)
		return 1
	}
	return 0
}
