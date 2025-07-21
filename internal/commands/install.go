// internal/commands/install.go
package commands

import (
	"fmt"
	"io"
	"os"
	"os/exec"
)

// InstallCommand copies the current binary to /usr/local/bin for global use.
func InstallCommand() error {
	dest := "/usr/local/bin/dsa-tools"

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("could not determine executable path: %w", err)
	}

	fmt.Printf("Installing dsa-tools to %s...\n", dest)

	// If not root, use sudo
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
		// If already root
		if err := copyFile(exePath, dest); err != nil {
			return err
		}
		if err := os.Chmod(dest, 0755); err != nil {
			return err
		}
	}

	fmt.Println("✅ dsa-tools installed successfully!")
	fmt.Println("You can now run: dsa-tools --help")
	return nil
}

// UninstallCommand removes the dsa-tools binary from /usr/local/bin.
func UninstallCommand() error {
	dest := "/usr/local/bin/dsa-tools"
	fmt.Printf("Uninstalling dsa-tools from %s...\n", dest)

	// If not root, use sudo
	if os.Geteuid() != 0 {
		cmd := exec.Command("sudo", "rm", "-f", dest)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("sudo rm failed: %w", err)
		}
	} else {
		if err := os.Remove(dest); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to remove binary: %w", err)
		}
	}

	fmt.Println("✅ dsa-tools uninstalled successfully!")
	return nil
}

// Simple file copy for root case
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
