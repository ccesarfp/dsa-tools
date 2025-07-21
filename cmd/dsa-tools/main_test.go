package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func captureStdout(f func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	f()
	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	return string(out)
}

func TestMain_NoArgs(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
	os.Args = []string{"dsa-tools"}

	out := captureStdout(func() { run() })
	if !strings.Contains(out, "No command provided.") {
		t.Errorf("Expected 'No command provided.' in output, got: %s", out)
	}
}

func TestMain_UnknownCommand(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
	os.Args = []string{"dsa-tools", "unknown-cmd"}

	out := captureStdout(func() { run() })
	if !strings.Contains(out, "unknown command") && !strings.Contains(out, "Error:") {
		t.Errorf("Expected error message in output, got: %s", out)
	}
}

func TestMain_HelpCommand(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
	os.Args = []string{"dsa-tools", "help"}

	out := captureStdout(func() { run() })
	if !strings.Contains(out, "Available commands:") {
		t.Errorf("Expected help output, got: %s", out)
	}
}
