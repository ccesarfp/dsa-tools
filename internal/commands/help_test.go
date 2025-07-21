package commands

import "testing"

func TestHelpCommand(t *testing.T) {
	err := HelpCommand()
	if err != nil {
		t.Errorf("HelpCommand() returned error: %v", err)
	}
}
