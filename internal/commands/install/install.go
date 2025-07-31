package install

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	"ccesarfp.com/dsa-tools/internal/config"
	"ccesarfp.com/dsa-tools/internal/core"
)

// InstallCommand copies the current binary to /usr/local/bin for global use.
func InstallCommand() error {
	if core.FileExists(config.InstallDir) {
		return fmt.Errorf("%s is already installed at %s", config.AppName, config.InstallDir)
	}

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("could not determine executable path: %w", err)
	}

	fmt.Printf("Installing %s to %s...\n", config.AppName, config.InstallDir)

	if os.Geteuid() != 0 {
		cmd := exec.Command("sudo", "cp", exePath, config.InstallDir)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("sudo copy failed: %w", err)
		}
		cmd = exec.Command("sudo", "chmod", "+x", config.InstallDir)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("sudo chmod failed: %w", err)
		}
	} else {
		if err := copyFile(exePath, config.InstallDir); err != nil {
			return err
		}
		if err := os.Chmod(config.InstallDir, 0755); err != nil {
			return err
		}
	}

	fmt.Println(core.ApplyColor(core.Green, fmt.Sprintf("%s installed successfully!", config.AppName)))
	fmt.Println("You can now run: ", config.AppName, " help")
	return nil
}

// copyFile is a simple file copy used when running as root
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
