package commands

import "fmt"

// HelpCommand prints the list of available commands.
func HelpCommand() error {
	VersionCommand()
	fmt.Println("Available commands:")
	fmt.Println("  migrate  Show migration help")
	fmt.Println("  install  Install dsa-tools globally (/usr/local/bin)")
	fmt.Println("  uninstall  Uninstall dsa-tools from /usr/local/bin")
	fmt.Println("  version  Show CLI version")
	fmt.Println("  help     Show this help message")
	return nil
}
