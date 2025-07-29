package obfuscate

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func TestHelpOutput(t *testing.T) {
	originalStdout := os.Stdout
	readPipe, writePipe, _ := os.Pipe()
	os.Stdout = writePipe

	err := Help()
	if err != nil {
		t.Fatalf("Help() returned an error: %v", err)
	}

	writePipe.Close()
	os.Stdout = originalStdout

	var buf bytes.Buffer
	io.Copy(&buf, readPipe)

	output := buf.String()

	expectedSections := []string{
		"Available obfuscate commands:",
		"Flags:",
		"String Array Transformations:",
		"Identifiers Transformations:",
		"Other Transformations:",
		"Example:",
	}

	for _, section := range expectedSections {
		if !strings.Contains(output, section) {
			t.Errorf("Help output missing expected section: %q", section)
		}
	}

	if !strings.Contains(output, "--path, -p") {
		t.Errorf("Help output missing expected flag: --path, -p")
	}
}
