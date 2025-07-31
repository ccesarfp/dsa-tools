package init

import (
	"errors"
	"strings"
	"testing"
)

func TestInitObfuscator_Success(t *testing.T) {
	original := installObfuscatorFunc
	defer func() { installObfuscatorFunc = original }()

	called := false
	installObfuscatorFunc = func() error {
		called = true
		return nil
	}

	err := Init()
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

	err := Init()
	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	expected := "Failed to install javascript-obfuscator"
	if !strings.Contains(err.Error(), expected) {
		t.Errorf("Unexpected error message: %v", err)
	}
}
