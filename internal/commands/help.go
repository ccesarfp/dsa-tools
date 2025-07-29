package commands

import (
	"fmt"

	"ccesarfp.com/dsa-tools/internal/utils"
)

// HelpCommand prints the list of available commands.
func HelpCommand() error {
	VersionCommand()
	fmt.Println("Available commands:")
	fmt.Println("  migrate    Show migration help")
	fmt.Println("  obfuscate  Show obfuscate help")

	if !utils.FileExists(dest) {
		fmt.Println("  install    Install dsa-tools globally (/usr/local/bin)")
	} else {
		fmt.Println("  uninstall  Uninstall dsa-tools from /usr/local/bin")
	}

	fmt.Println("  version    Show CLI version")
	fmt.Println("  help       Show this help message")
	return nil
}
