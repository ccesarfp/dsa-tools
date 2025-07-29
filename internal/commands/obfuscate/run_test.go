package obfuscate

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun_WithValidFiles(t *testing.T) {
	obfuscateJSFunc = func(input string, options map[string]interface{}) string {
		return "// obfuscated\n" + input
	}

	tmpDir := t.TempDir()
	srcFile := filepath.Join(tmpDir, "example.js")
	err := os.WriteFile(srcFile, []byte(`console.log("hello");`), 0644)
	if err != nil {
		t.Fatalf("Failed to write test JS file: %v", err)
	}

	destDir := filepath.Join(tmpDir, "out")

	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()
	os.Args = []string{
		"dsa-tools", "obfuscate:run",
		"--path", tmpDir,
		"--dest", destDir,
	}

	err = Run()
	if err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}

	outputFile := filepath.Join(destDir, "example.js")
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read obfuscated output file: %v", err)
	}
	if !strings.Contains(string(content), "// obfuscated") {
		t.Errorf("Obfuscated content not written as expected. Got:\n%s", string(content))
	}
}

func TestRun_NoJSFiles(t *testing.T) {
	tmpDir := t.TempDir()

	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()
	os.Args = []string{
		"dsa-tools", "obfuscate:run",
		"--path", tmpDir,
		"--dest", tmpDir + "/dest",
	}

	err := Run()
	if err != nil {
		t.Fatalf("Run() returned error on empty dir: %v", err)
	}
}

func TestRun_MissingFlags(t *testing.T) {
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()
	os.Args = []string{"dsa-tools", "obfuscate:run"}

	err := Run()
	if err == nil {
		t.Errorf("Expected error for missing flags, got nil")
	}
	expected := "you must provide both --path and --dest"
	if !strings.Contains(err.Error(), expected) {
		t.Errorf("Expected error to contain %q, got %q", expected, err.Error())
	}
}

func TestInitObfuscator_Success(t *testing.T) {
	original := installObfuscatorFunc
	defer func() { installObfuscatorFunc = original }()

	called := false
	installObfuscatorFunc = func() error {
		called = true
		return nil
	}

	err := InitObfuscator()
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if !called {
		t.Error("Expected installObfuscatorFunc to be called")
	}
}

func TestInitObfuscator_Failure(t *testing.T) {
	original := installObfuscatorFunc
	defer func() { installObfuscatorFunc = original }()

	installObfuscatorFunc = func() error {
		return errors.New("simulated install failure")
	}

	err := InitObfuscator()
	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	expected := "Failed to install javascript-obfuscator"
	if !strings.Contains(err.Error(), expected) {
		t.Errorf("Unexpected error message: %v", err)
	}
}
