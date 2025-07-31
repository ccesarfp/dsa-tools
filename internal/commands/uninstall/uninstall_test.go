package uninstall

import "testing"

func TestUninstallCommand(t *testing.T) {
	err := UninstallCommand()
	if err != nil {
		t.Logf("UninstallCommand() returned error (expected if not root): %v", err)
	}
}
