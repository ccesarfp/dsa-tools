package utils

import (
	"os"
	"testing"
)

func TestLoadEnvFile_Success(t *testing.T) {
	f, err := os.CreateTemp("", "testenvfile")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(f.Name())
	_, _ = f.WriteString("FOO=bar\nBAR=baz\n")
	f.Close()

	err = LoadEnvFile(f.Name())
	if err != nil {
		t.Errorf("LoadEnvFile() returned error: %v", err)
	}
	if os.Getenv("FOO") != "bar" || os.Getenv("BAR") != "baz" {
		t.Errorf("LoadEnvFile() did not set environment variables correctly")
	}
}

func TestLoadEnvFile_NotFound(t *testing.T) {
	err := LoadEnvFile("/tmp/nonexistentfile.env")
	if err == nil {
		t.Error("LoadEnvFile() should return error for missing file")
	}
}
