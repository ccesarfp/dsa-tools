package commands

import "testing"

func TestDispatchUnknown(t *testing.T) {
	err := Dispatch("unknown", nil)
	if err == nil {
		t.Error("Dispatch should return error for unknown command")
	}
}
