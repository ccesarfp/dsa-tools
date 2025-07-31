package migrate

import "testing"

func TestHelp(t *testing.T) {
	err := Help()
	if err != nil {
		t.Errorf("Help() returned error: %v", err)
	}
}
