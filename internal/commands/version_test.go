package commands

import "testing"

func TestVersionCommand(t *testing.T) {
	err := VersionCommand()
	if err != nil {
		t.Errorf("VersionCommand() returned error: %v", err)
	}
}
