package cli

import (
	"errors"
	"strings"

	"ccesarfp.com/dsa-tools/internal/commands/help"
	"ccesarfp.com/dsa-tools/internal/commands/install"
	migrate_fake_run "ccesarfp.com/dsa-tools/internal/commands/migrate/fake_run"
	migrate_help "ccesarfp.com/dsa-tools/internal/commands/migrate/help"
	migrate_init "ccesarfp.com/dsa-tools/internal/commands/migrate/init"
	migrate_run "ccesarfp.com/dsa-tools/internal/commands/migrate/run"
	migrate_status "ccesarfp.com/dsa-tools/internal/commands/migrate/status"
	obfuscate_help "ccesarfp.com/dsa-tools/internal/commands/obfuscate/help"
	obfuscate_init "ccesarfp.com/dsa-tools/internal/commands/obfuscate/init"
	obfuscate_run "ccesarfp.com/dsa-tools/internal/commands/obfuscate/run"
	"ccesarfp.com/dsa-tools/internal/commands/uninstall"
	"ccesarfp.com/dsa-tools/pkg/version"
)

// Dispatch routes the received command to the appropriate function.
func Dispatch(command string, args []string, subcommand string) error {
	switch strings.ToLower(command) {
	case "migrate":
		return DispathMigrateSubCommand(command, subcommand)
	case "obfuscate":
		return DispathObfuscateSubCommand(command, subcommand)
	case "install":
		return install.InstallCommand()
	case "uninstall":
		return uninstall.UninstallCommand()
	case "help":
		return help.HelpCommand()
	case "version":
		return version.VersionCommand()
	default:
		defer help.HelpCommand()
		return errors.New("unknown command: " + command)
	}
}

func DispathMigrateSubCommand(command string, subcommand string) error {
	switch strings.ToLower(subcommand) {
	case "help":
		return migrate_help.Help()
	case "init":
		return migrate_init.Init()
	case "run":
		return migrate_run.Run()
	case "status":
		return migrate_status.Status()
	case "fake-run":
		return migrate_fake_run.FakeRun()
	default:
		return migrate_help.Help()
	}
}

func DispathObfuscateSubCommand(command string, subcommand string) error {
	switch strings.ToLower(subcommand) {
	case "help":
		return obfuscate_help.Help()
	case "init":
		return obfuscate_init.Init()
	case "run":
		return obfuscate_run.Run()
	default:
		return obfuscate_help.Help()
	}
}
