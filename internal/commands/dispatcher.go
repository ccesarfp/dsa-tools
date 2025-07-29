package commands

import (
	"errors"
	"strings"

	"ccesarfp.com/dsa-tools/internal/commands/migrate"
	"ccesarfp.com/dsa-tools/internal/commands/obfuscate"
)

// Dispatch routes the received command to the appropriate function.
func Dispatch(command string, args []string) error {
	switch strings.ToLower(command) {
	case "migrate":
		return migrate.Help()
	case "migrate:init":
		return migrate.Init()
	case "migrate:run":
		return migrate.Run()
	case "migrate:status":
		return migrate.Status()
	case "migrate:fake-run":
		return migrate.FakeRun()
	case "obfuscate":
		return obfuscate.Help()
	case "obfuscate:run":
		return obfuscate.Run()
	case "install":
		return InstallCommand()
	case "uninstall":
		return UninstallCommand()
	case "help":
		return HelpCommand()
	case "version":
		return VersionCommand()
	default:
		defer HelpCommand()
		return errors.New("unknown command: " + command)
	}
}
