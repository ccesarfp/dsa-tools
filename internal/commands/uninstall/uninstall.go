package uninstall

import (
	"fmt"
	"os"
	"os/exec"

	"ccesarfp.com/dsa-tools/internal/config"
	"ccesarfp.com/dsa-tools/internal/core"
)

// UninstallCommand removes the dsa-tools binary from /usr/local/bin.
func UninstallCommand() error {
	if !core.FileExists(config.InstallDir) {
		return fmt.Errorf("%s is not installed at %s", config.AppName, config.InstallDir)
	}

	fmt.Printf("Uninstalling %s from %s...\n", config.AppName, config.InstallDir)

	if os.Geteuid() != 0 {
		cmd := exec.Command("sudo", "rm", "-f", config.InstallDir)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("sudo rm failed: %w", err)
		}
	} else {
		if err := os.Remove(config.InstallDir); err != nil {
			return fmt.Errorf("failed to remove binary: %w", err)
		}
	}

	fmt.Println(core.ApplyColor(core.Green, fmt.Sprintf("%s uninstalled successfully!", config.AppName)))
	return nil
}
