package commands

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	"ccesarfp.com/dsa-tools/internal/utils"
)

const (
	dest = "/usr/local/bin/dsa-tools"
)

// InstallCommand copies the current binary to /usr/local/bin for global use.
func InstallCommand() error {
	if utils.FileExists(dest) {
		return fmt.Errorf("dsa-tools is already installed at %s", dest)
	}

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("could not determine executable path: %w", err)
	}

	fmt.Printf("Installing dsa-tools to %s...\n", dest)

	if os.Geteuid() != 0 {
		cmd := exec.Command("sudo", "cp", exePath, dest)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("sudo copy failed: %w", err)
		}
		cmd = exec.Command("sudo", "chmod", "+x", dest)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("sudo chmod failed: %w", err)
		}
	} else {
		if err := copyFile(exePath, dest); err != nil {
			return err
		}
		if err := os.Chmod(dest, 0755); err != nil {
			return err
		}
	}

	fmt.Println(utils.ApplyColor(utils.Green, "dsa-tools installed successfully!"))
	fmt.Println("You can now run: dsa-tools help")
	return nil
}

// UninstallCommand removes the dsa-tools binary from /usr/local/bin.
func UninstallCommand() error {
	if !utils.FileExists(dest) {
		return fmt.Errorf("dsa-tools is not installed at %s", dest)
	}

	fmt.Printf("Uninstalling dsa-tools from %s...\n", dest)

	if os.Geteuid() != 0 {
		cmd := exec.Command("sudo", "rm", "-f", dest)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("sudo rm failed: %w", err)
		}
	} else {
		if err := os.Remove(dest); err != nil {
			return fmt.Errorf("failed to remove binary: %w", err)
		}
	}

	fmt.Println(utils.ApplyColor(utils.Green, "dsa-tools uninstalled successfully!"))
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
