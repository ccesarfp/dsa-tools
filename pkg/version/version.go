package version

import (
	"fmt"
	"strings"

	"ccesarfp.com/dsa-tools/internal/config"
)

// VersionCommand prints the CLI version.
func VersionCommand() error {
	fmt.Println(strings.Join([]string{config.AppName, " v", config.Version}, ""))
	return nil
}
