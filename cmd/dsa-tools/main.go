package main

import (
	"fmt"
	"os"
	"strings"

	"ccesarfp.com/dsa-tools/internal/commands"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("No command provided.")
		fmt.Println(strings.Repeat("-", 60))
		commands.HelpCommand()
		os.Exit(1)
	}

	command := os.Args[1]
	args := os.Args[2:]

	if err := commands.Dispatch(command, args); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}
