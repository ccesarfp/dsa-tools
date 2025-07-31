package help

import (
	"fmt"

	"ccesarfp.com/dsa-tools/internal/config"
	"ccesarfp.com/dsa-tools/internal/core"
	"ccesarfp.com/dsa-tools/pkg/version"
)

// HelpCommand prints the list of available commands.
func HelpCommand() error {
	version.VersionCommand()
	fmt.Println("Available commands:")
	fmt.Println("  migrate help   Show migration help")
	fmt.Println("  obfuscate help Show obfuscate help")

	if !core.FileExists(config.InstallDir) {
		fmt.Println("  install        Install", config.AppName, "globally (/usr/local/bin)")
	} else {
		fmt.Println("  uninstall      Uninstall", config.AppName, "from /usr/local/bin")
	}

	fmt.Println("  version        Show CLI version")
	fmt.Println("  help           Show this help message")
	return nil
}
