package commands

import (
	"fmt"
	"strings"
)

const (
	appName    = "dsa-tools"
	appVersion = "1.1.0"
)

// VersionCommand prints the CLI version.
func VersionCommand() error {
	fmt.Println(strings.Join([]string{appName, " v", appVersion}, ""))
	return nil
}
